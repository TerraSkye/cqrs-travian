package spieler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/player_villages"
	"cqrs-travian/engine/slices/statistics"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/infra/htmltest"
	"cqrs-travian/world"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/memory"
	"github.com/terraskye/eventsourcing/projection"
)

// The profile, own and another's, against the in-memory engine: the
// figures from the statistics, the villages most inhabitants first with
// the capital marked, the editing greyed on the own one and "Write
// message" on another's.
func TestProfile(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	es := memory.NewEventStore()
	ps := memory.NewProjectionStore()
	infra.SetProjectionStore(ps)

	queryBus := cqrs.NewQueryBus()
	cqrs.RegisterQueryHandlerFunc(queryBus, active_session.HandleGetSessionQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, village_overview.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, statistics.HandlePlayerQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, player_villages.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, world_map.HandleQuery)

	sessionProc, mapProc := active_session.NewProjector(), world_map.NewProjector()
	defs := []projection.Definition{
		{Name: active_session.ProjectionName, Handler: sessionProc, EventTypes: sessionProc.StreamFilter(), Reset: active_session.Reset},
		{Name: world_map.ProjectionName, Handler: mapProc, EventTypes: mapProc.StreamFilter(), Reset: world_map.Reset},
		village_overview.NewProjection(),
		statistics.NewProjection(),
		player_villages.NewProjection(),
		alliances.NewProjection(),
	}
	for _, d := range defs {
		d.PollInterval = 10 * time.Millisecond
		d.ClaimTTL = time.Second
		runner := projection.NewRunner(d, es, ps)
		go func() { _ = runner.Run(ctx) }()
	}
	router := mux.NewRouter()
	worldRouter := router.PathPrefix("/{worldId}").Subrouter()
	worldRouter.Use(infra.Session)
	MakeHttpHandler(worldRouter, nil, queryBus)

	w := uuid.New()
	grid := world.NewWorld(21)
	appendAll := func(stream uuid.UUID, evts ...cqrs.Event) {
		t.Helper()
		var envs []cqrs.Envelope
		for _, e := range evts {
			envs = append(envs, cqrs.Envelope{EventID: uuid.New(), StreamID: stream.String(), Event: e})
		}
		res, err := es.Save(t.Context(), envs, cqrs.Any{})
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range defs {
			if err := infra.WaitForProjectionAt(t.Context(), d.Name, res.GlobalPosition); err != nil {
				t.Fatal(err)
			}
		}
	}
	appendAll(w, &events.WorldCreated{WorldID: w, MapSize: 10})
	village := func(player uuid.UUID, name string, x, y int, capital bool) uuid.UUID {
		id := uuid.New()
		c, _ := grid.GetCoordinate(x, y)
		appendAll(id, &events.VillageCreated{WorldID: w, PlayerID: player, VillageID: id, Name: name, Coordinate: c, Tribe: support.Teutons, IsCapital: capital})
		return id
	}
	alice, bob, session := uuid.New(), uuid.New(), uuid.New()
	appendAll(w,
		&events.PlayerJoinedWorld{WorldID: w, PlayerID: alice, Username: "Alice", Tribe: support.Roman},
		&events.PlayerJoinedWorld{WorldID: w, PlayerID: bob, Username: "Bob", Tribe: support.Teutons},
	)
	village(alice, "Alpha", 1, 1, true)
	village(bob, "Home", 2, 3, true)
	second := village(bob, "Outpost", -4, 5, false)
	appendAll(second, &events.BuildingCompleted{WorldID: w, VillageID: second, QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, NewLevel: 5})
	appendAll(w, &events.PlayerLoggedIn{WorldID: w, Username: "Alice", SessionID: session})

	get := func(query string) htmltest.Node {
		t.Helper()
		req := httptest.NewRequest("GET", "/"+w.String()+"/spieler"+query, nil)
		req.AddCookie(&http.Cookie{Name: infra.CookieName(w.String()), Value: session.String()})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: %d %s", query, rec.Code, rec.Body)
		}
		body, _ := io.ReadAll(rec.Body)
		return htmltest.Parse(t, string(body))
	}

	// Bob's profile, seen by Alice.
	doc := get("?uid=" + bob.String())
	profile := doc.ByID("profile").Text()
	for _, want := range []string{"Player Bob", "Teutons", "Villages2", "Write message"} {
		if !strings.Contains(strings.Join(strings.Fields(profile), ""), strings.ReplaceAll(want, " ", "")) {
			t.Errorf("profile lacks %q: %s", want, profile)
		}
	}
	if doc.ByID("textmenu") != nil {
		t.Errorf("another's profile has the editing tabs")
	}
	rows := doc.ByID("villages").Children("tbody")[0].Children("tr")
	if len(rows) != 2 || !strings.Contains(rows[0].Text(), "Outpost") || !strings.Contains(rows[1].Text(), "Home (Capital)") {
		t.Fatalf("villages: %d, first %q", len(rows), rows[0].Text())
	}
	c, _ := grid.GetCoordinate(-4, 5)
	if href, _ := rows[0].All("a", "")[0].Attr("href"); href != "/"+w.String()+"/karte?d="+strconv.Itoa(grid.Id(c))+"&c=a0" {
		t.Errorf("Outpost links to %q", href)
	}

	// Her own, by default.
	doc = get("")
	if !strings.Contains(doc.ByID("profile").Text(), "Player Alice") || doc.ByID("textmenu") == nil || strings.Contains(doc.ByID("profile").Text(), "Write message") {
		t.Errorf("own profile: %s", doc.ByID("content").Text())
	}

	// Nobody's.
	req := httptest.NewRequest("GET", "/"+w.String()+"/spieler?uid="+uuid.NewString(), nil)
	req.AddCookie(&http.Cookie{Name: infra.CookieName(w.String()), Value: session.String()})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown player: %d", rec.Code)
	}
}
