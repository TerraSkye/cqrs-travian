package reports

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/archive_report"
	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/slices/delete_report"
	"cqrs-travian/engine/slices/plus_features"
	"cqrs-travian/engine/slices/read_report"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/memory"
	"github.com/terraskye/eventsourcing/projection"
)

// Archiving a report and moving it back through the list's buttons
// (image inputs post name.x), against the in-memory engine.
func TestArchivingReports(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	es := memory.NewEventStore()
	ps := memory.NewProjectionStore()
	infra.SetProjectionStore(ps)

	queryBus := cqrs.NewQueryBus()
	cqrs.RegisterQueryHandlerFunc(queryBus, active_session.HandleGetSessionQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, village_overview.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, battle_reports.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, plus_features.HandleQuery)
	commandBus := cqrs.NewCommandBus(100, 2)
	t.Cleanup(commandBus.Stop)
	cqrs.Register(commandBus, archive_report.NewCommandHandler(es))
	cqrs.Register(commandBus, delete_report.NewCommandHandler(es))
	cqrs.Register(commandBus, read_report.NewCommandHandler(es))

	sessionProc := active_session.NewProjector()
	defs := []projection.Definition{
		{Name: active_session.ProjectionName, Handler: sessionProc, EventTypes: sessionProc.StreamFilter(), Reset: active_session.Reset},
		village_overview.NewProjection(),
		battle_reports.NewProjection(),
		plus_features.NewProjection(),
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
	MakeHttpHandler(worldRouter, nil, queryBus, commandBus)

	w := uuid.New()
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
	alice, bob, home, target, session := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	appendAll(w, &events.WorldCreated{WorldID: w, MapSize: 10},
		&events.PlayerJoinedWorld{WorldID: w, PlayerID: alice, Username: "Alice", Tribe: support.Roman},
		&events.PlayerJoinedWorld{WorldID: w, PlayerID: bob, Username: "Bob", Tribe: support.Roman})
	appendAll(home, &events.VillageCreated{WorldID: w, PlayerID: alice, VillageID: home, Name: "Rome", Tribe: support.Roman, IsCapital: true})
	appendAll(target, &events.VillageCreated{WorldID: w, PlayerID: bob, VillageID: target, Name: "Gaulia", Tribe: support.Roman, IsCapital: true})
	appendAll(w, &events.BattleResolved{WorldID: w, BattleID: uuid.New(), MovementID: uuid.New(), AttackerVillage: home, AttackerPlayer: alice, DefenderVillage: target,
		AttackerTroopsBefore: support.Troops{support.Legionnaire: 10}, AttackerTroopsAfter: support.Troops{support.Legionnaire: 10}, AttackerWon: true, Raid: true})
	appendAll(w, &events.PlayerLoggedIn{WorldID: w, Username: "Alice", SessionID: session})

	do := func(method, query string, form url.Values) *httptest.ResponseRecorder {
		t.Helper()
		var body io.Reader
		if form != nil {
			body = strings.NewReader(form.Encode())
		}
		req := httptest.NewRequest(method, "/"+w.String()+"/berichte"+query, body)
		if form != nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		req.AddCookie(&http.Cookie{Name: infra.CookieName(w.String()), Value: session.String()})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	reports := func(query string) []string {
		t.Helper()
		rec := do("GET", query, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: %d %s", query, rec.Code, rec.Body)
		}
		var ids []string
		for _, part := range strings.Split(rec.Body.String(), `name="n`)[1:] {
			if i := strings.Index(part, `value="`); i >= 0 {
				ids = append(ids, part[i+7:i+7+36])
			}
		}
		return ids
	}
	listed := reports("")
	if len(listed) != 1 {
		t.Fatalf("Alice's reports: %v", listed)
	}
	report := listed[0]

	// Without Plus the archive refuses; with it the report moves.
	if rec := do("POST", "", url.Values{"n1": {report}, "archive.x": {"3"}, "archive.y": {"4"}}); rec.Code != http.StatusInternalServerError {
		t.Errorf("archive without Plus: %d", rec.Code)
	}
	appendAll(alice, &events.PlusAccountActivated{WorldID: w, PlayerID: alice, Feature: support.PlusAccount, ExpiresTick: 1 << 40})
	if rec := do("POST", "", url.Values{"n1": {report}, "archive.x": {"3"}, "archive.y": {"4"}}); rec.Code != http.StatusFound {
		t.Fatalf("archive: %d %s", rec.Code, rec.Body)
	}
	if got := reports(""); len(got) != 0 {
		t.Errorf("all after archiving: %v", got)
	}
	if got := reports("?t=5"); len(got) != 1 || got[0] != report {
		t.Errorf("archive: %v", got)
	}
	// Back from the archive.
	if rec := do("POST", "?t=5", url.Values{"n1": {report}, "start.x": {"1"}, "start.y": {"1"}}); rec.Code != http.StatusFound || !strings.HasSuffix(rec.Header().Get("Location"), "?t=5") {
		t.Fatalf("back: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if got := reports(""); len(got) != 1 {
		t.Errorf("all after moving back: %v", got)
	}
	// Delete still deletes.
	if rec := do("POST", "", url.Values{"n1": {report}, "del.x": {"1"}, "del.y": {"1"}}); rec.Code != http.StatusFound {
		t.Fatalf("delete: %d", rec.Code)
	}
	if got := reports(""); len(got) != 0 {
		t.Errorf("after deleting: %v", got)
	}
}
