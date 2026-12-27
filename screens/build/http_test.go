package build

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/send_resources"
	sendui "cqrs-travian/engine/slices/send_resources/ui"
	"cqrs-travian/engine/slices/send_troops"
	"cqrs-travian/engine/slices/trade_offers"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/memory"
	"github.com/terraskye/eventsourcing/projection"
)

// harness runs the build page against the in-memory engine: the read
// models it shows and the Marketplace's send command.
type harness struct {
	t        *testing.T
	es       *memory.EventStore
	router   *mux.Router
	world    uuid.UUID
	sessions map[string]uuid.UUID
	villages map[string]uuid.UUID
	defs     []projection.Definition
}

func newHarness(t *testing.T) *harness {
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	es := memory.NewEventStore()
	ps := memory.NewProjectionStore()
	infra.SetProjectionStore(ps)

	commandBus := cqrs.NewCommandBus(100, 2)
	t.Cleanup(commandBus.Stop)
	cqrs.Register(commandBus, send_resources.NewCommandHandler(es))
	cqrs.Register(commandBus, send_troops.NewCancelCommandHandler(es))

	queryBus := cqrs.NewQueryBus()
	cqrs.RegisterQueryHandlerFunc(queryBus, active_session.HandleGetSessionQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, village_overview.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, world_map.HandleTileQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, world_map.HandleVillageByNameQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, trade_offers.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, trade_offers.HandleOwnQuery)

	sessionProc, mapProc := active_session.NewProjector(), world_map.NewProjector()
	defs := []projection.Definition{
		{Name: active_session.ProjectionName, Handler: sessionProc, EventTypes: sessionProc.StreamFilter(), Reset: active_session.Reset},
		{Name: world_map.ProjectionName, Handler: mapProc, EventTypes: mapProc.StreamFilter(), Reset: world_map.Reset},
		village_overview.NewProjection(),
		trade_offers.NewProjection(),
	}
	var runners []*projection.Runner
	for _, d := range defs {
		d.PollInterval = 10 * time.Millisecond
		d.ClaimTTL = time.Second
		runner := projection.NewRunner(d, es, ps)
		runners = append(runners, runner)
		go func() { _ = runner.Run(ctx) }()
	}
	commandBus.Use(func(next cqrs.CommandHandler[cqrs.Command]) cqrs.CommandHandler[cqrs.Command] {
		return func(ctx context.Context, command cqrs.Command) (cqrs.AppendResult, error) {
			result, err := next(ctx, command)
			for _, r := range runners {
				r.Nudge()
			}
			return result, err
		}
	})

	router := mux.NewRouter()
	worldRouter := router.PathPrefix("/{worldId}").Subrouter()
	worldRouter.Use(infra.Session)
	MakeHttpHandler(worldRouter, nil, queryBus, commandBus)

	h := &harness{t: t, es: es, router: router, world: uuid.New(), sessions: map[string]uuid.UUID{}, villages: map[string]uuid.UUID{}, defs: defs}
	h.append(h.world, &events.WorldCreated{WorldID: h.world, Name: "test", Seed: 7, TicksPerMinute: 60, SpeedMultiplier: 1, MapSize: 6})
	return h
}

func (h *harness) append(stream uuid.UUID, evts ...cqrs.Event) {
	h.t.Helper()
	var envs []cqrs.Envelope
	for _, e := range evts {
		envs = append(envs, cqrs.Envelope{EventID: uuid.New(), StreamID: stream.String(), Event: e})
	}
	res, err := h.es.Save(h.t.Context(), envs, cqrs.Any{})
	if err != nil {
		h.t.Fatal(err)
	}
	for _, d := range h.defs {
		if err := infra.WaitForProjectionAt(h.t.Context(), d.Name, res.GlobalPosition); err != nil {
			h.t.Fatal(err)
		}
	}
}

// freeTile is an empty village tile, the first from (x, y) eastwards.
func (h *harness) freeTile(x, y int) *world_map.TileReadModel {
	h.t.Helper()
	for ; x <= 6; x++ {
		tile, err := world_map.HandleTileQuery(h.t.Context(), world_map.TileQuery{WorldID: h.world, X: x, Y: y})
		if err == nil && tile.IsVillage && !tile.Occupied {
			return tile
		}
	}
	h.t.Fatalf("no free tile on row %d", y)
	return nil
}

// join adds a Roman player with a village called name on tile, a
// Marketplace at level 1 on slot 22, and logs them in.
func (h *harness) join(name string, tile *world_map.TileReadModel) uuid.UUID {
	player, village, session := uuid.New(), uuid.New(), uuid.New()
	h.append(h.world, &events.PlayerJoinedWorld{WorldID: h.world, PlayerID: player, VillageID: village, Username: name, Tribe: support.Roman, Coordinate: tile.Coordinate})
	h.append(village,
		&events.VillageCreated{WorldID: h.world, PlayerID: player, VillageID: village, Name: name, Tribe: support.Roman, Coordinate: tile.Coordinate, IsCapital: true, SpeedMultiplier: 1, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingCompleted{WorldID: h.world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Marketplace, Slot: 22, NewLevel: 1},
	)
	h.append(h.world, &events.PlayerLoggedIn{WorldID: h.world, Username: name, SessionID: session})
	h.sessions[name], h.villages[name] = session, village
	return player
}

func (h *harness) do(as string, req *http.Request) *httptest.ResponseRecorder {
	req.AddCookie(&http.Cookie{Name: infra.CookieName(h.world.String()), Value: h.sessions[as].String()})
	w := httptest.NewRecorder()
	h.router.ServeHTTP(w, req)
	return w
}

func (h *harness) page(as, query string) string {
	h.t.Helper()
	w := h.do(as, httptest.NewRequest("GET", "/"+h.world.String()+"/build"+query, nil))
	if w.Code != http.StatusOK {
		h.t.Fatalf("GET %s: %d %s", query, w.Code, w.Body.String())
	}
	b, _ := io.ReadAll(w.Body)
	return string(b)
}

func (h *harness) post(as, path string, form url.Values) *httptest.ResponseRecorder {
	h.t.Helper()
	req := httptest.NewRequest("POST", "/"+h.world.String()+path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return h.do(as, req)
}

func expect(t *testing.T, page string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q:\n%s", want, page)
		}
	}
}

// The Marketplace sends in two steps, as 17.tpl did: the form names the
// amounts and the target, by name or coordinates; the check shows the
// target, its player, the time and the merchants; OK sends them, and both
// villages see them on their way.
func TestSendResources(t *testing.T) {
	h := newHarness(t)
	aliceTile, bobTile := h.freeTile(-6, 0), h.freeTile(-6, 3)
	h.join("Alpha", aliceTile)
	bob := h.join("Bobtown", bobTile)

	form := h.page("Alpha", "?id=22")
	expect(t, form, `name="ft" value="check"`, `id="send_select" class="send_res"`, "Merchants 1/1", "Each merchant can carry <b>500</b> units of resource", "var haendler = 1; var carry = 500;")

	send := func(values url.Values) string {
		t.Helper()
		values.Set("id", "22")
		w := h.post("Alpha", "/build/send-resources", values)
		if w.Code != http.StatusOK {
			t.Fatalf("POST %v: %d %s", values, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	coords := func(tile *world_map.TileReadModel) (string, string) {
		return strconv.Itoa(tile.Coordinate.X()), strconv.Itoa(tile.Coordinate.Y())
	}
	bx, by := coords(bobTile)
	ax, ay := coords(aliceTile)

	// The checks, in 17.tpl's order; the form keeps what was filled in.
	for name, c := range map[string]struct {
		values url.Values
		want   string
	}{
		"nowhere":      {url.Values{"ft": {"check"}, "r1": {"100"}, "dname": {"Atlantis"}}, sendui.ErrNoTarget},
		"home":         {url.Values{"ft": {"check"}, "r1": {"100"}, "x": {ax}, "y": {ay}}, sendui.ErrSameVillage},
		"nothing":      {url.Values{"ft": {"check"}, "x": {bx}, "y": {by}}, sendui.ErrNoResources},
		"too much":     {url.Values{"ft": {"check"}, "r1": {"300"}, "r2": {"201"}, "x": {bx}, "y": {by}}, sendui.ErrTooFew},
		"to the empty": {url.Values{"ft": {"check"}, "r1": {"100"}, "x": {"6"}, "y": {"6"}}, sendui.ErrNoTarget},
	} {
		t.Run(name, func(t *testing.T) {
			page := send(c.values)
			expect(t, page, `<span class="error"><b>`+c.want+`</b></span>`, `name="ft" value="check"`)
			if r1 := c.values.Get("r1"); r1 != "" {
				expect(t, page, `name="r1" id="r1" value="`+r1+`"`)
			}
		})
	}

	// The check, by name: the target, its player, one merchant.
	check := send(url.Values{"ft": {"check"}, "r1": {"100"}, "r4": {"50"}, "dname": {"Bobtown"}})
	expect(t, check, `name="ft" value="mk1"`, `id="target_validate"`, ">Bobtown("+bx+"|"+by+")", "/spieler?uid="+bob.String()+`">Bobtown</a>`, "<th>Merchants:</th><td>1</td>", `name="r4" id="r4" value="50" readonly`)

	// OK sends them.
	w := h.post("Alpha", "/build/send-resources", url.Values{"ft": {"mk1"}, "id": {"22"}, "r1": {"100"}, "r2": {"0"}, "r3": {"0"}, "r4": {"50"}, "x": {bx}, "y": {by}})
	if w.Code != http.StatusFound || !strings.HasSuffix(w.Header().Get("Location"), "/build?id=22") {
		t.Fatalf("send: %d %s %s", w.Code, w.Header().Get("Location"), w.Body.String())
	}
	expect(t, h.page("Alpha", "?id=22"), "Merchants 0/1", "<h4>Own merchants on the way:</h4>", "Transport to Bobtown", `alt="Lumber" title="Lumber">100 | `, `alt="Crop" title="Crop">50`)
	expect(t, h.page("Bobtown", "?id=22"), "<h4>Merchants coming:</h4>", "Transport from Alpha")
}

// The Rally Point's abort link calls a party back (build.php:215-231):
// only its own village's player can, and either way the Rally Point
// shows again.
func TestCallingTroopsBack(t *testing.T) {
	h := newHarness(t)
	h.join("Alpha", h.freeTile(-6, 0))
	h.join("Bobtown", h.freeTile(-6, 3))
	alpha, bob := h.villages["Alpha"], h.villages["Bobtown"]
	raid := uuid.New()
	h.append(alpha, &events.TroopsSent{WorldID: h.world, MovementID: raid, FromVillageID: alpha, ToVillageID: bob, Troops: support.Troops{support.Legionnaire: 5}, MovementType: support.MovementRaid, DepartureTick: 0, ArrivalTick: 1000})

	callBack := func(as string) {
		t.Helper()
		w := h.do(as, httptest.NewRequest("GET", "/"+h.world.String()+"/build?id=39&mode=troops&cancel=1&moveid="+raid.String(), nil))
		if w.Code != http.StatusFound || w.Header().Get("Location") != "/"+h.world.String()+"/build?id=39" {
			t.Fatalf("%s: %d %s", as, w.Code, w.Header().Get("Location"))
		}
	}
	callBack("Bobtown") // not his: nothing happens
	if v, _ := village_overview.HandleQuery(t.Context(), village_overview.Query{VillageID: alpha}); v.Data.TroopsOut[0].Returning {
		t.Fatalf("called back by a stranger")
	}
	callBack("Alpha")
	a, _ := village_overview.HandleQuery(t.Context(), village_overview.Query{VillageID: alpha})
	if out := a.Data.TroopsOut; len(out) != 1 || !out[0].Returning {
		t.Errorf("out = %+v", out)
	}
	b, _ := village_overview.HandleQuery(t.Context(), village_overview.Query{VillageID: bob})
	if len(b.Data.TroopsIncoming) != 0 {
		t.Errorf("Bobtown still sees it coming")
	}
}
