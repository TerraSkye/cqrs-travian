package a2b

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/processors/troop_movement"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/slices/delete_report"
	"cqrs-travian/engine/slices/oases"
	"cqrs-travian/engine/slices/plus_features"
	"cqrs-travian/engine/slices/read_report"
	"cqrs-travian/engine/slices/resolve_oasis_raid"
	"cqrs-travian/engine/slices/send_back_reinforcement"
	"cqrs-travian/engine/slices/send_troops"
	"cqrs-travian/engine/slices/spawn_oasis"
	"cqrs-travian/engine/slices/troop_arrival"
	"cqrs-travian/engine/slices/troops_en_route"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/build"
	"cqrs-travian/screens/karte_detail"
	"cqrs-travian/screens/reports"
	"cqrs-travian/world"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/memory"
	"github.com/terraskye/eventsourcing/projection"
)

// harness runs the page against the in-memory engine: the event store,
// the projections it reads, the command handlers of a send and of an
// oasis raid, the troop_movement processor's work (run by hand, as a
// runner would, once the world's tick reaches a party), and the Rally
// Point, map tile and reports pages the flow lands on.
type harness struct {
	t        *testing.T
	es       *memory.EventStore
	router   *mux.Router
	world    uuid.UUID
	sessions map[string]uuid.UUID
	villages map[string]uuid.UUID
	enRoute  *troops_en_route.TodoList
	movement automation.Definition[infra.Todo[troops_en_route.Movement]]
}

func newHarness(t *testing.T) *harness {
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	es := memory.NewEventStore()
	ps := memory.NewProjectionStore()
	infra.SetProjectionStore(ps)

	commandBus := cqrs.NewCommandBus(100, 2)
	t.Cleanup(commandBus.Stop)
	cqrs.Register(commandBus, send_troops.NewCommandHandler(es))
	cqrs.Register(commandBus, send_troops.NewReturnCommandHandler(es))
	cqrs.Register(commandBus, spawn_oasis.NewCommandHandler(es))
	cqrs.Register(commandBus, read_report.NewCommandHandler(es))
	cqrs.Register(commandBus, delete_report.NewCommandHandler(es))
	cqrs.Register(commandBus, resolve_oasis_raid.NewCommandHandler(es))
	cqrs.Register(commandBus, troop_arrival.NewReinforceCommandHandler(es))
	cqrs.Register(commandBus, send_back_reinforcement.NewCommandHandler(es))
	cqrs.Register(commandBus, troop_arrival.NewResolveBattleCommandHandler(es))

	queryBus := cqrs.NewQueryBus()
	cqrs.RegisterQueryHandlerFunc(queryBus, active_session.HandleGetSessionQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, village_overview.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, world_map.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, world_map.HandleTileQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, world_map.HandleVillageByNameQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, battle_reports.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, oases.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, plus_features.HandleQuery)

	sessionProc, mapProc := active_session.NewProjector(), world_map.NewProjector()
	enRoute := troops_en_route.NewTodoList()
	var runners []*projection.Runner
	for _, d := range []projection.Definition{
		{Name: active_session.ProjectionName, Handler: sessionProc, EventTypes: sessionProc.StreamFilter(), Reset: active_session.Reset},
		{Name: world_map.ProjectionName, Handler: mapProc, EventTypes: mapProc.StreamFilter(), Reset: world_map.Reset},
		village_overview.NewProjection(),
		troops_en_route.NewProjection(enRoute),
		battle_reports.NewProjection(),
		oases.NewProjection(),
		plus_features.NewProjection(),
	} {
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
	build.MakeHttpHandler(worldRouter, nil, queryBus, commandBus)
	karte_detail.MakeHttpHandler(worldRouter, nil, queryBus)
	reports.MakeHttpHandler(worldRouter, nil, queryBus, commandBus)

	h := &harness{t: t, es: es, router: router, world: uuid.New(), sessions: make(map[string]uuid.UUID), villages: make(map[string]uuid.UUID), enRoute: enRoute}
	h.movement = troop_movement.NewAutomation(enRoute, nil, nil, commandBus, queryBus)
	h.append(h.world, &events.WorldCreated{WorldID: h.world, Name: "test", Seed: 7, TicksPerMinute: 60, SpeedMultiplier: 1, MapSize: 6})
	return h
}

func (h *harness) append(stream uuid.UUID, evts ...cqrs.Event) {
	h.t.Helper()
	envelopes := make([]cqrs.Envelope, 0, len(evts))
	for _, e := range evts {
		envelopes = append(envelopes, cqrs.Envelope{EventID: uuid.New(), StreamID: stream.String(), Event: e})
	}
	res, err := h.es.Save(h.t.Context(), envelopes, cqrs.Any{})
	if err != nil {
		h.t.Fatal(err)
	}
	h.waitAt(res.GlobalPosition)
}

func (h *harness) waitAt(position uint64) {
	h.t.Helper()
	for _, name := range []string{active_session.ProjectionName, world_map.ProjectionName, village_overview.ProjectionName, troops_en_route.ProjectionName, battle_reports.ProjectionName, oases.ProjectionName, plus_features.ProjectionName} {
		if err := infra.WaitForProjectionAt(h.t.Context(), name, position); err != nil {
			h.t.Fatal(err)
		}
	}
}

// tick advances the world to tick and works the parties that are due,
// as the troop_movement runner does, then waits for the read models.
func (h *harness) tick(tick int64) {
	h.t.Helper()
	h.append(h.world, &events.Tick{WorldID: h.world, TickCount: tick})
	claimed, err := h.enRoute.Claim(h.t.Context(), automation.ClaimRequest{MaxPerKey: 10, Lease: time.Second})
	if err != nil {
		h.t.Fatal(err)
	}
	for _, item := range claimed {
		if err := h.movement.Work(h.t.Context(), item); err != nil {
			h.t.Fatal(err)
		}
	}
	// The commands ran synchronously: wait for the log's end.
	head, err := h.es.Head(h.t.Context())
	if err != nil {
		h.t.Fatal(err)
	}
	h.waitAt(head)
}

func (h *harness) village(name string) *village_overview.Village {
	h.t.Helper()
	v, err := village_overview.HandleQuery(h.t.Context(), village_overview.Query{VillageID: h.villages[name]})
	if err != nil {
		h.t.Fatal(err)
	}
	return v.Data
}

func (h *harness) getPath(as, path string) *httptest.ResponseRecorder {
	h.t.Helper()
	return h.do(as, httptest.NewRequest("GET", "/"+h.world.String()+path, nil))
}

// send goes through the three steps of a2b: the form, the confirmation
// and the send, and fails on anything but the redirect to the Rally
// Point.
func (h *harness) send(as string, form url.Values) {
	h.t.Helper()
	confirm := body(h.t, h.post(as, form))
	if !strings.Contains(confirm, `name="a" value="533374"`) {
		h.t.Fatalf("no confirmation: %s", confirm)
	}
	form.Set("a", confirmKey)
	w := h.post(as, form)
	if w.Code != http.StatusFound || !strings.HasSuffix(w.Header().Get("Location"), "/build?id=39") {
		h.t.Fatalf("send: %d %s %s", w.Code, w.Header().Get("Location"), w.Body.String())
	}
}

// tiles finds a free village tile and an oasis tile of the generated map.
func (h *harness) tile(oasis bool, skip int) *world_map.TileReadModel {
	h.t.Helper()
	for x := -6; x <= 6; x++ {
		for y := -6; y <= 6; y++ {
			tile, err := world_map.HandleTileQuery(h.t.Context(), world_map.TileQuery{WorldID: h.world, X: x, Y: y})
			if err != nil {
				h.t.Fatal(err)
			}
			if tile.IsOasis == oasis && !tile.Occupied {
				if skip == 0 {
					return tile
				}
				skip--
			}
		}
	}
	h.t.Fatalf("no tile (oasis %v)", oasis)
	return nil
}

// join adds a player with a Roman capital village on tile, with a Rally
// Point at the level and troops, and logs them in.
func (h *harness) join(name string, tile *world_map.TileReadModel, rallyPoint int, troops support.Troops) uuid.UUID {
	player, village, session := uuid.New(), uuid.New(), uuid.New()
	h.append(h.world, &events.PlayerJoinedWorld{WorldID: h.world, PlayerID: player, VillageID: village, Username: name, Tribe: support.Roman, Coordinate: tile.Coordinate})
	evts := []cqrs.Event{&events.VillageCreated{WorldID: h.world, PlayerID: player, VillageID: village, Name: name + "'s village", Tribe: support.Roman, Coordinate: tile.Coordinate, IsCapital: true, SpeedMultiplier: 1, ResourceFieldLayout: support.ResourceFieldLayout(3)}}
	if rallyPoint > 0 {
		evts = append(evts, &events.BuildingCompleted{WorldID: h.world, VillageID: village, QueueID: uuid.New(), BuildingType: support.RallyPoint, Slot: support.RallyPointSlot, NewLevel: rallyPoint})
	}
	for tt, n := range troops {
		evts = append(evts, &events.TroopTrainingCompleted{WorldID: h.world, VillageID: village, QueueID: uuid.New(), TroopType: tt, Amount: int(n)})
	}
	h.append(village, evts...)
	h.append(h.world, &events.PlayerLoggedIn{WorldID: h.world, Username: name, SessionID: session})
	h.sessions[name] = session
	h.villages[name] = village
	return player
}

func (h *harness) do(as string, req *http.Request) *httptest.ResponseRecorder {
	req.AddCookie(&http.Cookie{Name: infra.CookieName(h.world.String()), Value: h.sessions[as].String()})
	w := httptest.NewRecorder()
	h.router.ServeHTTP(w, req)
	return w
}

func (h *harness) get(as, query string) *httptest.ResponseRecorder {
	h.t.Helper()
	return h.do(as, httptest.NewRequest("GET", "/"+h.world.String()+"/a2b"+query, nil))
}

func (h *harness) post(as string, form url.Values) *httptest.ResponseRecorder {
	h.t.Helper()
	req := httptest.NewRequest("POST", "/"+h.world.String()+"/a2b", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return h.do(as, req)
}

func body(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	b, _ := io.ReadAll(w.Body)
	return string(b)
}

func expect(t *testing.T, page string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q:\n%s", want, page)
		}
	}
}

func coords(tile *world_map.TileReadModel) (string, string) {
	return strconv.Itoa(tile.Coordinate.X()), strconv.Itoa(tile.Coordinate.Y())
}

func TestTheFormPrefillsTheTileAndRaidsAnOasisInThreeSteps(t *testing.T) {
	h := newHarness(t)
	home, oasis := h.tile(false, 0), h.tile(true, 0)
	h.join("smoker", home, 1, support.Troops{support.Legionnaire: 10, support.EquitesLegati: 2})
	x, y := coords(oasis)

	// Step 1 from the map: coordinates prefilled, raid preselected, the
	// other missions disabled.
	page := body(t, h.get("smoker", "?z="+strconv.Itoa(oasis.TileID)+"&o"))
	expect(t, page, `name="x" value="`+x+`"`, `name="y" value="`+y+`"`, `name="c" value="4" type="radio" checked="checked"`, `name="c" value="2" type="radio" disabled="disabled"`, `name="c" value="3" type="radio" disabled="disabled"`,
		`name="t1" value="" maxlength="6" type="text"`, `(10)</a>`, `name="t2" value="" maxlength="6" type="text"`, `<span class="none">(0)</span>`, `id="btn_ok"`)

	// A reinforcement to an oasis is refused on the form.
	page = body(t, h.post("smoker", url.Values{"b": {"1"}, "t1": {"5"}, "c": {"2"}, "x": {x}, "y": {y}}))
	expect(t, page, `You can&#39;t reinforce this village/oasis`)

	// Step 2: the confirmation.
	page = body(t, h.post("smoker", url.Values{"b": {"1"}, "t1": {"5"}, "c": {"4"}, "x": {x}, "y": {y}}))
	expect(t, page, `<h1>Raid to Unoccupied oasis</h1>`, `Unoccupied oasis (`+x+`|`+y+`)`, `<td>Nature</td>`, `name="a" value="533374"`, `name="t1" value="5" type="hidden"`, `name="c" value="4" type="hidden"`, `<th>Arrived:</th>`, `<div class="in">in 0:`)
	if strings.Contains(page, "ctar1") || strings.Contains(page, `name="spy"`) {
		t.Errorf("a raid without catapults has no options")
	}

	// Step 3: sent, back to the Rally Point.
	w := h.post("smoker", url.Values{"a": {"533374"}, "t1": {"5"}, "c": {"4"}, "x": {x}, "y": {y}})
	if w.Code != http.StatusFound || w.Header().Get("Location") != "/"+h.world.String()+"/build?id=39" {
		t.Fatalf("send: %d %s %s", w.Code, w.Header().Get("Location"), w.Body.String())
	}
	v, err := village_overview.HandleQuery(t.Context(), village_overview.Query{VillageID: h.villages["smoker"]})
	if err != nil {
		t.Fatal(err)
	}
	if out := v.Data.TroopsOut; len(out) != 1 || !out[0].TargetIsOasis || out[0].ToVillageID != oasis.OasisID || out[0].MovementType != support.MovementRaid || out[0].Troops[support.Legionnaire] != 5 || out[0].ToName != support.OasisName {
		t.Errorf("sent = %+v", out)
	}
	if v.Data.Troops[support.Legionnaire] != 5 {
		t.Errorf("at home: %v", v.Data.Troops)
	}
}

func TestTheFormChecksAsTheLegacyDid(t *testing.T) {
	h := newHarness(t)
	home, other := h.tile(false, 0), h.tile(false, 1)
	h.join("smoker", home, 1, support.Troops{support.Legionnaire: 10, support.EquitesLegati: 2, support.FireCatapult: 3})
	h.join("victim", other, 1, nil)
	x, y := coords(other)
	hx, hy := coords(home)

	page := body(t, h.post("smoker", url.Values{"b": {"1"}, "c": {"3"}, "x": {x}, "y": {y}}))
	expect(t, page, `You need to select min. one troop`)
	page = body(t, h.post("smoker", url.Values{"b": {"1"}, "t1": {"11"}, "c": {"3"}, "x": {x}, "y": {y}}))
	expect(t, page, `You can&#39;t send more units than you have`)
	page = body(t, h.post("smoker", url.Values{"b": {"1"}, "t1": {"1"}, "c": {"3"}, "x": {"999"}, "y": {"999"}}))
	expect(t, page, `Coordinates do not exist`)
	page = body(t, h.post("smoker", url.Values{"b": {"1"}, "t1": {"1"}, "c": {"3"}, "dname": {"nobody"}}))
	expect(t, page, `Village doesn&#39;t exist`)
	page = body(t, h.post("smoker", url.Values{"b": {"1"}, "t1": {"1"}, "c": {"3"}, "dname": {"victim's village"}, "x": {x}, "y": {y}}))
	expect(t, page, `Insert name or coordinates`)
	page = body(t, h.post("smoker", url.Values{"b": {"1"}, "t1": {"1"}, "c": {"7"}, "x": {x}, "y": {y}}))
	expect(t, page, `Invalid attack type.`)
	page = body(t, h.post("smoker", url.Values{"b": {"1"}, "t1": {"1"}, "c": {"2"}, "x": {hx}, "y": {hy}}))
	expect(t, page, `You cannot send troops to the village they are in`)

	// By name: a normal attack with catapults offers the target list.
	page = body(t, h.post("smoker", url.Values{"b": {"1"}, "t1": {"4"}, "t8": {"3"}, "c": {"3"}, "dname": {"victim's village"}}))
	expect(t, page, `<h1>Normal attack to victim&#39;s village</h1>`, `<td>victim</td>`, `name="ctar1"`, `(will be attacked by catapult(s))`, `name="t8" value="3" type="hidden"`, `name="x" value="`+x+`" type="hidden"`)
	if strings.Contains(page, `name="ctar2"`) {
		t.Errorf("a second row needs Rally Point 20 and 20 catapults")
	}
	// A raid with catapults warns.
	page = body(t, h.post("smoker", url.Values{"b": {"1"}, "t8": {"3"}, "c": {"4"}, "x": {x}, "y": {y}}))
	expect(t, page, `<h1>Raid to victim&#39;s village</h1>`, `they dont shoot with raids`)
	// Only scouts: a scouting mission with its options.
	page = body(t, h.post("smoker", url.Values{"b": {"1"}, "t4": {"2"}, "c": {"3"}, "x": {x}, "y": {y}}))
	expect(t, page, `<h1>Scout to victim&#39;s village</h1>`, `name="spy" value="1" checked="checked"`, `name="c" value="1" type="hidden"`)
	// Sent as a scouting mission with the defences option.
	w := h.post("smoker", url.Values{"a": {"533374"}, "t4": {"2"}, "c": {"1"}, "spy": {"2"}, "x": {x}, "y": {y}})
	if w.Code != http.StatusFound {
		t.Fatalf("send: %d %s", w.Code, w.Body.String())
	}
	v, _ := village_overview.HandleQuery(t.Context(), village_overview.Query{VillageID: h.villages["smoker"]})
	if out := v.Data.TroopsOut; len(out) != 1 || out[0].MovementType != support.MovementSpy || out[0].ToName != "victim's village" || out[0].Troops[support.EquitesLegati] != 2 {
		t.Errorf("sent = %+v", out)
	}
	// The command's own rules reach the form too: a second party of
	// scouts no longer at home.
	page = body(t, h.post("smoker", url.Values{"a": {"533374"}, "t4": {"2"}, "c": {"1"}, "x": {x}, "y": {y}}))
	expect(t, page, send_troops.ErrNotEnoughTroops.Error())
}

func TestWithoutARallyPointTheVillagePageOpens(t *testing.T) {
	h := newHarness(t)
	h.join("smoker", h.tile(false, 0), 0, nil)
	w := h.get("smoker", "")
	if w.Code != http.StatusFound || !strings.HasSuffix(w.Header().Get("Location"), "/dorf2") {
		t.Errorf("got %d %s", w.Code, w.Header().Get("Location"))
	}
	// A send-back key the village has no party for opens the ordinary
	// form (a2b.php:140-160).
	page := body(t, h.getAs("smoker", 1))
	expect(t, page, `<table id="coords"`)
	if strings.Contains(page, "Send units back") {
		t.Errorf("an unknown party opened the send-back form")
	}
}

// getAs opens the page with a send-back key of no party, for a player
// with a Rally Point.
func (h *harness) getAs(name string, rallyPoint int) *httptest.ResponseRecorder {
	h.append(h.villages[name], &events.BuildingCompleted{WorldID: h.world, VillageID: h.villages[name], QueueID: uuid.New(), BuildingType: support.RallyPoint, Slot: support.RallyPointSlot, NewLevel: rallyPoint})
	return h.get(name, "?w="+uuid.New().String())
}

var _ = world.NewCoordinate

// A raid on an unoccupied oasis from the map's tile page: the link
// carries the tile and preselects the raid, the three steps send it,
// the Rally Point shows it on its way, the arrival spawns the oasis and
// fights its animals, the party returns with the bounty (on the Rally
// Point and in the report), and comes home with the loot.
func TestARaidOnAnOasisThroughToTheReport(t *testing.T) {
	h := newHarness(t)
	home, oasis := h.tile(false, 0), h.tile(true, 0)
	h.join("smoker", home, 1, support.Troops{support.EquitesImperatoris: 40})
	x, y := coords(oasis)

	// The tile page: the animals and the raid link with z and o.
	page := body(t, h.getPath("smoker", "/karte?d="+strconv.Itoa(oasis.TileID)+"&c=a0"))
	doc := htmltest.Parse(t, page)
	htmltest.CheckLinks(t, doc)
	link := ""
	for _, a := range doc.ByID("options").All("a", "") {
		if strings.Contains(a.Text(), "Raid Unoccupied oasis") {
			link, _ = a.Attr("href")
		}
	}
	if link != "/"+h.world.String()+"/a2b?z="+strconv.Itoa(oasis.TileID)+"&o" {
		t.Fatalf("raid link = %q", link)
	}
	animalsBefore := doc.ByID("troop_info").All("img", "unit")
	if len(animalsBefore) == 0 {
		t.Errorf("the tile page shows no animals")
	}

	// The form from that link, then the send.
	page = body(t, h.getPath("smoker", strings.TrimPrefix(link, "/"+h.world.String())))
	ins := htmltest.Parse(t, page).ByID("coords").Inputs()
	if vx, _ := ins["x"].Attr("value"); vx != x {
		t.Errorf("x prefilled %q, want %s", vx, x)
	}
	h.send("smoker", url.Values{"b": {"1"}, "t5": {"40"}, "c": {"4"}, "x": {x}, "y": {y}})

	// The Rally Point: the raid on its way with its countdown.
	page = body(t, h.getPath("smoker", "/build?id=39"))
	doc = htmltest.Parse(t, page)
	htmltest.CheckLinks(t, doc)
	tables := doc.All("table", "troop_details")
	if len(tables) != 2 || !strings.Contains(tables[1].Children("thead")[0].Text(), "Raid on Unoccupied oasis") || len(tables[1].All("tbody", "infos")) != 1 {
		t.Fatalf("%d tables on the Rally Point: %s", len(tables), page)
	}
	if ids := doc.TimerIDs(); len(ids) != 1 || ids[0] != 1 {
		t.Errorf("timers = %v", ids)
	}
	out := h.village("smoker").TroopsOut
	if len(out) != 1 || !out[0].TargetIsOasis {
		t.Fatalf("out = %+v", out)
	}

	// Arrival: the oasis is spawned and raided; the party turns round.
	h.tick(out[0].ArrivalTick)
	o, err := oases.HandleQuery(t.Context(), oases.Query{OasisID: oasis.OasisID})
	if err != nil || o.Data.Raids != 1 {
		t.Fatalf("oasis after the raid: %v %v", o, err)
	}
	back := h.village("smoker").TroopsOut
	if len(back) != 1 || !back[0].Returning || back[0].Resources == (support.Resources{}) || back[0].ToName != support.OasisName {
		t.Fatalf("returning = %+v", back)
	}
	loot := back[0].Resources
	page = body(t, h.getPath("smoker", "/build?id=39"))
	doc = htmltest.Parse(t, page)
	tables = doc.All("table", "troop_details")
	if len(tables) != 2 || !strings.Contains(tables[0].Children("thead")[0].Text(), "Return from Unoccupied oasis") {
		t.Fatalf("Rally Point after the raid: %d tables", len(tables))
	}
	if goods := tables[0].All("tbody", "goods"); len(goods) != 1 || !strings.Contains(goods[0].Text(), strconv.FormatInt(loot[0], 10)) {
		t.Errorf("no bounty row with %v", loot)
	}
	for _, hd := range doc.All("h4", "") {
		if strings.HasPrefix(hd.Text(), "Incoming") && hd.Text() != "Incoming troops (1)" {
			t.Errorf("heading %q", hd.Text())
		}
	}

	// The report, listed and in full: the oasis as the defender with its
	// animals, the bounty.
	page = body(t, h.getPath("smoker", "/berichte"))
	doc = htmltest.Parse(t, page)
	var reportLink string
	for _, a := range doc.All("a", "") {
		if strings.Contains(a.Text(), "attacks Unoccupied Oasis") {
			reportLink, _ = a.Attr("href")
		}
	}
	if reportLink == "" {
		t.Fatalf("no report listed: %s", page)
	}
	// Unopened, the report is "(new)" and counts as unread (the header's
	// report icon).
	if !strings.Contains(doc.ByID("overview").Text(), "(new)") {
		t.Errorf("the unopened report is not marked (new)")
	}
	if rep, _ := battle_reports.HandleQuery(t.Context(), battle_reports.Query{PlayerID: h.village("smoker").PlayerID}); rep.Unread != 1 {
		t.Errorf("unread reports = %d, want 1", rep.Unread)
	}
	page = body(t, h.getPath("smoker", strings.TrimPrefix(reportLink, "/"+h.world.String())))
	doc = htmltest.Parse(t, page)
	defender := doc.All("table", "defender")
	if doc.ByID("attacker") == nil || len(defender) != 1 || !strings.Contains(defender[0].Text(), "Nature from the village Unoccupied Oasis") || len(defender[0].Find(func(n htmltest.Node) bool {
		c, _ := n.Attr("class")
		return n.Data == "img" && strings.Contains(c, "unit u3")
	})) == 0 {
		t.Errorf("report sides: %s", page)
	}
	if !strings.Contains(doc.ByID("attacker").Text(), "Bounty") {
		t.Errorf("report without the bounty")
	}
	rep, _ := battle_reports.HandleQuery(t.Context(), battle_reports.Query{PlayerID: h.village("smoker").PlayerID})
	if len(rep.Data) != 1 || rep.Data[0].Loot != loot || len(rep.Data[0].Defender.Losses) == 0 {
		t.Errorf("report = %+v", rep.Data)
	}
	// Opened, it is read: no longer new, nothing unread.
	if rep.Unread != 0 || !rep.Data[0].Read {
		t.Errorf("after opening: unread = %d, read = %v", rep.Unread, rep.Data[0].Read)
	}
	if list := body(t, h.getPath("smoker", "/berichte")); strings.Contains(list, "(new)") {
		t.Errorf("the opened report is still (new)")
	}

	// The tile page shows fewer animals now.
	page = body(t, h.getPath("smoker", "/karte?d="+strconv.Itoa(oasis.TileID)+"&c=a0"))
	after := htmltest.Parse(t, page).ByID("troop_info").Text()
	before := doc.Text() // unrelated; the counts are compared below
	_ = before
	sum := func(animals support.Troops) (n int64) {
		for _, c := range animals {
			n += c
		}
		return n
	}
	if sum(o.Data.AnimalsNow()) >= sum(support.InitialOasisAnimals(oasis.Tile.LayoutID(), oasis.Seed, oasis.TileID)) {
		t.Errorf("the raid killed nothing: %v vs %v (%s)", o.Data.AnimalsNow(), support.InitialOasisAnimals(oasis.Tile.LayoutID(), oasis.Seed, oasis.TileID), after)
	}

	// Home with the loot.
	h.tick(back[0].ArrivalTick)
	v := h.village("smoker")
	if len(v.TroopsOut) != 0 || v.Troops[support.EquitesImperatoris] == 0 {
		t.Errorf("not home: out %+v troops %v", v.TroopsOut, v.Troops)
	}
	if stock := v.Resources; stock[0] <= 750 {
		t.Errorf("no loot in the stock: %v", stock)
	}

	// Ticked and deleted, the report leaves the list.
	list := htmltest.Parse(t, body(t, h.getPath("smoker", "/berichte")))
	box := list.ByID("overview").All("input", "check")
	if len(box) != 1 {
		t.Fatalf("checkboxes = %d", len(box))
	}
	id, _ := box[0].Attr("value")
	req := httptest.NewRequest("POST", "/"+h.world.String()+"/berichte", strings.NewReader(url.Values{"n1": {id}, "del.x": {"1"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if w := h.do("smoker", req); w.Code != http.StatusFound {
		t.Fatalf("delete: %d %s", w.Code, w.Body)
	}
	if rep, _ := battle_reports.HandleQuery(t.Context(), battle_reports.Query{PlayerID: h.village("smoker").PlayerID}); len(rep.Data) != 0 {
		t.Errorf("after the delete: %d reports", len(rep.Data))
	}
	if page := body(t, h.getPath("smoker", "/berichte")); !strings.Contains(page, "There are no reports available.") {
		t.Errorf("the list still shows the report")
	}
}

// An attack on a village through the map's "Send troops" link: the
// victim's Rally Point lists it as incoming with hidden counts and the
// sender linked to the map; a reinforcement stands as the sender's
// troops abroad.
func TestAnAttackOnAVillageReachesTheRallyPoints(t *testing.T) {
	h := newHarness(t)
	home, other := h.tile(false, 0), h.tile(false, 1)
	h.join("smoker", home, 1, support.Troops{support.Legionnaire: 10})
	h.join("victim", other, 1, nil)
	vtile, _ := world_map.HandleTileQuery(t.Context(), world_map.TileQuery{WorldID: h.world, X: other.Coordinate.X(), Y: other.Coordinate.Y()})
	x, y := coords(other)

	page := body(t, h.getPath("smoker", "/karte?d="+strconv.Itoa(vtile.TileID)+"&c=a0"))
	link := ""
	for _, a := range htmltest.Parse(t, page).ByID("options").All("a", "") {
		if strings.Contains(a.Text(), "Send troops") {
			link, _ = a.Attr("href")
		}
	}
	if link != "/"+h.world.String()+"/a2b?s=2&z="+strconv.Itoa(vtile.TileID) {
		t.Fatalf("send troops link = %q", link)
	}
	page = body(t, h.getPath("smoker", strings.TrimPrefix(link, "/"+h.world.String())))
	if ins := htmltest.Parse(t, page).ByID("coords").Inputs(); func() string { v, _ := ins["x"].Attr("value"); return v }() != x {
		t.Errorf("x not prefilled from z")
	}
	h.send("smoker", url.Values{"b": {"1"}, "t1": {"6"}, "c": {"3"}, "x": {x}, "y": {y}})
	// A tick later, so the reinforcement arrives after the attack: in the
	// same tick the order of the two would decide whether the attack
	// kills it.
	h.tick(h.village("smoker").CurrentTick + 1)
	h.send("smoker", url.Values{"b": {"1"}, "t1": {"2"}, "c": {"2"}, "x": {x}, "y": {y}})

	page = body(t, h.getPath("victim", "/build?id=39"))
	doc := htmltest.Parse(t, page)
	htmltest.CheckLinks(t, doc)
	tables := doc.All("table", "troop_details")
	if len(tables) != 3 {
		t.Fatalf("victim's Rally Point has %d tables: %s", len(tables), page)
	}
	attack := tables[0]
	head := attack.Children("thead")[0]
	if !strings.Contains(head.Text(), "Attack on victim's village") || !strings.Contains(head.Text(), "smoker's village") {
		t.Errorf("incoming heading %q", head.Text())
	}
	if href, _ := head.All("a", "")[0].Attr("href"); !strings.HasPrefix(href, "/"+h.world.String()+"/karte?d=") {
		t.Errorf("sender link %q", href)
	}
	counts := attack.All("tbody", "units")[0].Children("tr")[1].Children("td")
	for _, c := range counts {
		if c.Text() != "?" {
			t.Errorf("the victim sees the count %q", c.Text())
		}
	}
	if !strings.Contains(tables[1].Children("thead")[0].Text(), "Reinforcement for victim's village") {
		t.Errorf("second incoming %q", tables[1].Children("thead")[0].Text())
	}
	if ids := doc.TimerIDs(); !htmltest.Contiguous(ids) || len(ids) != 2 {
		t.Errorf("timers = %v", ids)
	}

	// The reinforcement arrives: stationed on the victim's page, abroad
	// on the sender's.
	out := h.village("smoker").TroopsOut
	var attackAt, reinf int64
	for _, m := range out {
		switch m.MovementType {
		case support.MovementReinforce:
			reinf = m.ArrivalTick
		case support.MovementAttack:
			attackAt = m.ArrivalTick
		}
	}
	if attackAt >= reinf {
		t.Fatalf("the attack arrives at %d, the reinforcement at %d", attackAt, reinf)
	}
	h.tick(attackAt)
	h.tick(reinf)
	page = body(t, h.getPath("victim", "/build?id=39"))
	if !strings.Contains(page, "Troops from smoker&#39;s village</a>") || !strings.Contains(page, `<div class="sback"><a href="/`+h.world.String()+`/a2b?w=`) {
		t.Errorf("victim's page lacks the stationed troops: %s", page)
	}
	page = body(t, h.getPath("smoker", "/build?id=39"))
	if !strings.Contains(page, "<h4>Troops in other villages</h4>") || !strings.Contains(page, "Reinforcement for victim&#39;s village</a>") {
		t.Errorf("sender's page lacks the troops abroad")
	}
}

// Sending a stationed reinforcement back: the host sends part of it
// from its Rally Point (a2b?w=), the sender the rest from its own (?r=);
// both walks end at home with the troops back in the village.
func TestSendingReinforcementsBack(t *testing.T) {
	h := newHarness(t)
	home, other := h.tile(false, 0), h.tile(false, 1)
	h.join("smoker", home, 1, support.Troops{support.Legionnaire: 10})
	h.join("host", other, 1, nil)
	x, y := coords(other)
	h.send("smoker", url.Values{"b": {"1"}, "t1": {"6"}, "c": {"2"}, "x": {x}, "y": {y}})
	h.tick(h.village("smoker").TroopsOut[0].ArrivalTick)
	if h.village("host").Guests[support.Legionnaire] != 6 {
		t.Fatalf("not stationed: %v", h.village("host").Guests)
	}

	// The host's link opens the form with the whole party.
	page := body(t, h.getPath("host", "/build?id=39"))
	var link string
	for _, a := range htmltest.Parse(t, page).All("a", "") {
		if a.Text() == "Send back" {
			link, _ = a.Attr("href")
		}
	}
	if !strings.Contains(link, "/a2b?w=") {
		t.Fatalf("host's Send back link %q", link)
	}
	page = body(t, h.getPath("host", strings.TrimPrefix(link, "/"+h.world.String())))
	doc := htmltest.Parse(t, page)
	htmltest.CheckLinks(t, doc)
	expect(t, page, "<h1>Send units back</h1>", "Send units back to smoker&#39;s village", `name="c" value="8"`, `<span class="none">(6)</span>`)
	ins := doc.ByID("troops").Inputs()
	if v, _ := ins["t1"].Attr("value"); v != "6" {
		t.Errorf("t1 prefilled %q", v)
	}
	ckey := strings.SplitN(link, "w=", 2)[1]

	// Too many is refused with the legacy message; 2 go home.
	page = body(t, h.post("host", url.Values{"c": {"8"}, "ckey": {ckey}, "t1": {"7"}}))
	expect(t, page, html.EscapeString(send_back_reinforcement.ErrTooMany.Error()), "<h1>Send units back</h1>")
	w := h.post("host", url.Values{"c": {"8"}, "ckey": {ckey}, "t1": {"2"}})
	if w.Code != http.StatusFound || !strings.HasSuffix(w.Header().Get("Location"), "/build?id=39") {
		t.Fatalf("send back: %d %s", w.Code, w.Body.String())
	}
	if g := h.village("host").Guests[support.Legionnaire]; g != 4 {
		t.Errorf("host still feeds %d", g)
	}
	smoker := h.village("smoker")
	if len(smoker.Abroad) != 1 || smoker.Abroad[0].Troops[support.Legionnaire] != 4 {
		t.Errorf("abroad = %+v", smoker.Abroad)
	}
	// A stranger cannot send the party back.
	h.join("stranger", h.tile(false, 2), 1, nil)
	expect(t, body(t, h.post("stranger", url.Values{"c": {"8"}, "ckey": {ckey}, "t1": {"1"}})), html.EscapeString(send_back_reinforcement.ErrNotYours.Error()))

	// The sender's Rally Point: the walk home, and its own link for the rest.
	page = body(t, h.getPath("smoker", "/build?id=39"))
	expect(t, page, "Return from host&#39;s village", "/a2b?r="+ckey)
	w = h.post("smoker", url.Values{"c": {"8"}, "ckey": {ckey}, "t1": {"4"}})
	if w.Code != http.StatusFound {
		t.Fatalf("sender's send back: %d %s", w.Code, w.Body.String())
	}
	if len(h.village("host").Reinforcements) != 0 || len(h.village("smoker").Abroad) != 0 {
		t.Errorf("the party is still stationed")
	}

	// Both walks end at home.
	last := int64(0)
	for _, m := range h.village("smoker").TroopsOut {
		last = max(last, m.ArrivalTick)
	}
	h.tick(last)
	smoker = h.village("smoker")
	if smoker.Troops[support.Legionnaire] != 10 || len(smoker.TroopsOut) != 0 {
		t.Errorf("home: %v, still out %d", smoker.Troops, len(smoker.TroopsOut))
	}
}
