package allianz

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/slices/change_diplomacy"
	"cqrs-travian/engine/slices/change_member_role"
	"cqrs-travian/engine/slices/create_alliance"
	"cqrs-travian/engine/slices/invite_to_alliance"
	"cqrs-travian/engine/slices/kick_member"
	"cqrs-travian/engine/slices/leave_alliance"
	"cqrs-travian/engine/slices/player_alliance"
	"cqrs-travian/engine/slices/player_medals"
	"cqrs-travian/engine/slices/respond_to_invitation"
	"cqrs-travian/engine/slices/update_alliance_description"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/screens/layout"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/memory"
	"github.com/terraskye/eventsourcing/projection"
)

// harness runs the page against the in-memory engine: the event store,
// the projections it reads and the alliance command handlers.
type harness struct {
	t        *testing.T
	es       *memory.EventStore
	router   *mux.Router
	world    uuid.UUID
	sessions map[string]uuid.UUID
}

func newHarness(t *testing.T) *harness {
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	es := memory.NewEventStore()
	ps := memory.NewProjectionStore()
	infra.SetProjectionStore(ps)

	commandBus := cqrs.NewCommandBus(100, 2)
	t.Cleanup(commandBus.Stop)
	cqrs.Register(commandBus, create_alliance.NewCommandHandler(es))
	cqrs.Register(commandBus, invite_to_alliance.NewCommandHandler(es))
	cqrs.Register(commandBus, invite_to_alliance.NewWithdrawCommandHandler(es))
	cqrs.Register(commandBus, respond_to_invitation.NewAcceptCommandHandler(es))
	cqrs.Register(commandBus, respond_to_invitation.NewDeclineCommandHandler(es))
	cqrs.Register(commandBus, leave_alliance.NewCommandHandler(es))
	cqrs.Register(commandBus, kick_member.NewCommandHandler(es))
	cqrs.Register(commandBus, change_member_role.NewCommandHandler(es))
	cqrs.Register(commandBus, update_alliance_description.NewCommandHandler(es))
	cqrs.Register(commandBus, update_alliance_description.NewRenameCommandHandler(es))
	cqrs.Register(commandBus, change_diplomacy.NewOfferCommandHandler(es))
	cqrs.Register(commandBus, change_diplomacy.NewRespondCommandHandler(es))
	cqrs.Register(commandBus, change_diplomacy.NewCancelCommandHandler(es))

	queryBus := cqrs.NewQueryBus()
	cqrs.RegisterQueryHandlerFunc(queryBus, active_session.HandleGetSessionQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, village_overview.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, battle_reports.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, player_medals.HandleAllianceQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandleByTagQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandleListQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandleInvitationsQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandlePlayerQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, player_alliance.HandleQuery)

	sessionProc := active_session.NewProjector()
	var runners []*projection.Runner
	for _, d := range []projection.Definition{
		{Name: active_session.ProjectionName, Handler: sessionProc, EventTypes: sessionProc.StreamFilter(), Reset: active_session.Reset},
		village_overview.NewProjection(),
		battle_reports.NewProjection(),
		alliances.NewProjection(),
		player_medals.NewProjection(),
		player_alliance.NewProjection(),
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
	worldRouter.Use(layout.ChromeMiddleware(queryBus))
	MakeHttpHandler(worldRouter, nil, queryBus, commandBus)

	return &harness{t: t, es: es, router: router, world: uuid.New(), sessions: make(map[string]uuid.UUID)}
}

// append saves events on one stream and waits for the projections.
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
	for _, name := range []string{active_session.ProjectionName, village_overview.ProjectionName, alliances.ProjectionName, player_alliance.ProjectionName} {
		if err := infra.WaitForProjectionAt(h.t.Context(), name, res.GlobalPosition); err != nil {
			h.t.Fatal(err)
		}
	}
}

// join adds a player with a capital village holding an Embassy at the
// level, and logs them in.
func (h *harness) join(name string, embassy int) uuid.UUID {
	player, village, session := uuid.New(), uuid.New(), uuid.New()
	h.append(h.world, &events.PlayerJoinedWorld{WorldID: h.world, PlayerID: player, VillageID: village, Username: name})
	h.append(village, &events.VillageCreated{WorldID: h.world, PlayerID: player, VillageID: village, Name: name + "'s village", IsCapital: true})
	if embassy > 0 {
		h.append(village, &events.BuildingCompleted{WorldID: h.world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Embassy, Slot: 25, NewLevel: embassy})
	}
	h.append(h.world, &events.PlayerLoggedIn{WorldID: h.world, Username: name, SessionID: session})
	h.sessions[name] = session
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
	return h.do(as, httptest.NewRequest("GET", "/"+h.world.String()+"/allianz"+query, nil))
}

func (h *harness) page(as, query string) string {
	h.t.Helper()
	w := h.get(as, query)
	if w.Code != http.StatusOK {
		h.t.Fatalf("GET %s as %s: %d %s", query, as, w.Code, w.Body.String())
	}
	body, _ := io.ReadAll(w.Body)
	return string(body)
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

func refuse(t *testing.T, page string, unwanted ...string) {
	t.Helper()
	for _, s := range unwanted {
		if strings.Contains(page, s) {
			t.Errorf("page has %q:\n%s", s, page)
		}
	}
}

func TestAllianz(t *testing.T) {
	h := newHarness(t)
	h.join("Alice", 3)
	bob := h.join("Bob", 1)
	h.join("Carol", 0)
	h.join("Dave", 3)

	// Without an alliance the page is the Embassy's body: Alice may found,
	// Bob only join, Carol neither.
	expect(t, h.page("Alice", ""), `id="found"`, `name="ally1"`, `Level 3`)
	refuse(t, h.page("Alice", ""), `id="textmenu"`)
	expect(t, h.page("Bob", ""), `id="join"`, "There are no invitations available.")
	refuse(t, h.page("Bob", ""), `id="found"`)
	refuse(t, h.page("Carol", ""), `id="found"`, `id="join"`)

	// Founding: errors stay on the form, success leads to the overview.
	w := h.post("Alice", "/allianz/found", url.Values{"ft": {"ali1"}, "ally1": {""}, "ally2": {"Legion"}})
	expect(t, w.Body.String(), "tag empty", `value="Legion"`)
	w = h.post("Alice", "/allianz/found", url.Values{"ft": {"ali1"}, "ally1": {"LEG"}, "ally2": {"Legion"}})
	if w.Code != http.StatusSeeOther {
		t.Fatalf("found: %d %s", w.Code, w.Body.String())
	}
	overview := h.page("Alice", "")
	// Alice's own requests make her "Now online" (infra/activity).
	expect(t, overview, `<img class="online1" src="/assets/img/x.gif" title="Now online" alt="Now online">`)
	expect(t, overview, "<h1>LEG - Legion</h1>", `id="textmenu"`, `id="profile"`, `id="member"`, "Alliance founder", ">Alice<", "<th>Rank</th><td>1.</td>")
	// A second alliance with the same tag is refused; Dave founds his own.
	expect(t, h.post("Dave", "/allianz/found", url.Values{"ally1": {"LEG"}, "ally2": {"Other"}}).Body.String(), "tag taken")
	if w := h.post("Dave", "/allianz/found", url.Values{"ally1": {"HRD"}, "ally2": {"Horde"}}); w.Code != http.StatusSeeOther {
		t.Fatalf("Dave founds: %d %s", w.Code, w.Body.String())
	}

	// Options: the founder sees every option; the invite form and its errors.
	expect(t, h.page("Alice", "?s=5"), `id="options"`, `value="1"`, `value="2"`, `value="3"`, `value="4"`, `value="6"`, `value="11"`, `value="100"`)
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"4"}, "a": {"4"}, "a_name": {"Nobody"}})
	expect(t, w.Body.String(), `id="invite"`, "there is no user with the name")
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"4"}, "a": {"4"}, "a_name": {"Alice"}})
	expect(t, w.Body.String(), "invite yourself")
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"4"}, "a": {"4"}, "a_name": {"Bob"}})
	expect(t, w.Body.String(), "Invite sent", `id="invitations"`, ">Bob<")
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"4"}, "a": {"4"}, "a_name": {"Carol"}})
	expect(t, w.Body.String(), "Invite sent")

	// Bob sees the invitation on his Embassy page and accepts; Carol has no Embassy.
	bobPage := h.page("Bob", "")
	expect(t, bobPage, `id="join"`, "Legion", "accept")
	carolPage := h.page("Carol", "")
	refuse(t, carolPage, `id="join"`)
	invitation := bobPage[strings.Index(bobPage, "a=3&amp;d=")+10:]
	invitation = invitation[:36]
	if w := h.get("Bob", "?a=3&d="+invitation); w.Code != http.StatusSeeOther {
		t.Fatalf("accept: %d %s", w.Code, w.Body.String())
	}
	expect(t, h.page("Bob", ""), "<h1>LEG - Legion</h1>", ">Bob<")
	// Bob has no permissions: the options show only quitting, and a kick is refused.
	bobOptions := h.page("Bob", "?s=5")
	expect(t, bobOptions, `value="11"`)
	refuse(t, bobOptions, `value="2"`, `value="4"`)
	if w := h.post("Bob", "/allianz", url.Values{"s": {"5"}, "o": {"2"}, "a": {"2"}, "a_user": {"x"}}); w.Code != http.StatusSeeOther {
		t.Errorf("kick without permission: %d", w.Code)
	}

	// Alice gives Bob a position with the kick right.
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"1"}, "a_user": {bob.String()}})
	expect(t, w.Body.String(), `id="rights"`, `name="e2"`, "Name:</th><td>Bob")
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"1"}, "a": {"1"}, "a_user": {bob.String()}, "a_titel": {"Bouncer"}, "e2": {"1"}, "e4": {"1"}})
	expect(t, w.Body.String(), "Permissions updated", `value="Bouncer"`, `name="e2" value="1" checked`)
	expect(t, h.page("Alice", ""), `<th>Bouncer</th><td><a href="/`+h.world.String()+`/spieler?uid=`+bob.String()+`">Bob</a></td>`)
	expect(t, h.page("Bob", "?s=5"), `value="2"`, `value="4"`)

	// Description and name.
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"3"}, "a": {"3"}, "be1": {"We come in peace"}, "be2": {"meet at 8"}})
	expect(t, w.Body.String(), `id="edit"`, "We come in peace", "meet at 8")
	expect(t, h.page("Alice", ""), "We come in peace", "meet at 8")
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"100"}, "a": {"100"}, "ally1": {"HRD"}, "ally2": {"Legion"}})
	expect(t, w.Body.String(), "tag taken")
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"100"}, "a": {"100"}, "ally1": {"LEG"}, "ally2": {"The Legion"}})
	expect(t, w.Body.String(), "Name or Tag changed", "<h1>LEG - The Legion</h1>")

	// Diplomacy: Alice offers Dave a pact, Dave sees and accepts it.
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"6"}, "a": {"6"}, "a_name": {"XXX"}, "dipl": {"2"}})
	expect(t, w.Body.String(), "alliance does not exist")
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"6"}, "a": {"6"}, "a_name": {"LEG"}, "dipl": {"2"}})
	expect(t, w.Body.String(), "you cannot invite your own alliance")
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"6"}, "a": {"6"}, "a_name": {"HRD"}, "dipl": {"2"}})
	expect(t, w.Body.String(), "Invite sent", `id="own"`, ">HRD<", ">Nap<", `value="101"`)
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"6"}, "a": {"6"}, "a_name": {"HRD"}, "dipl": {"1"}})
	expect(t, w.Body.String(), "already sent a pact")
	davePage := h.post("Dave", "/allianz", url.Values{"s": {"5"}, "o": {"6"}}).Body.String()
	expect(t, davePage, `id="foreign"`, ">LEG<", `value="103"`)
	after := davePage[strings.Index(davePage, `name="o" value="103"`):]
	after = after[strings.Index(after, `name="id" value="`)+len(`name="id" value="`):]
	offer := after[:36]
	w = h.post("Dave", "/allianz", url.Values{"s": {"5"}, "o": {"103"}, "id": {offer}})
	expect(t, w.Body.String(), `id="existing"`, `value="104"`)
	expect(t, h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"6"}}).Body.String(), `id="existing"`, ">HRD<")
	// The news links the players and alliances it names.
	expect(t, stripTags(h.page("Alice", "?s=4")), "Horde accepted the non-aggression pact of The Legion.", "Alice has invited Bob into the alliance.", "The alliance has been founded by Alice.")
	expect(t, h.page("Alice", "?s=4"), `id="events"`, `/spieler?uid=`+bob.String()+`">Bob</a> into the alliance.`, `/allianz?aid=`+h.allianceID(t, "HRD")+`">Horde</a> accepted`)

	// Another alliance's overview has no menu; the attacks tab is empty.
	foreign := h.page("Alice", "?aid="+h.allianceID(t, "HRD"))
	expect(t, foreign, "<h1>HRD - Horde</h1>")
	refuse(t, foreign, `id="textmenu"`)
	expect(t, h.page("Alice", "?s=3"), `id="offs"`, "There are no reports available.")

	// Bob kicks Carol? Carol never joined: the kick form lists Bob only; Alice kicks Bob.
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"2"}, "a": {"2"}, "a_user": {bob.String()}})
	expect(t, w.Body.String(), "Bob has been kicked from the alliance")
	expect(t, h.page("Bob", ""), `id="join"`)

	// The founder alone quits; the alliance is gone and the Embassy page is back.
	w = h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"11"}})
	expect(t, w.Body.String(), `id="quit"`, `name="pw"`)
	if w := h.post("Alice", "/allianz", url.Values{"s": {"5"}, "o": {"11"}, "a": {"11"}, "pw": {"x"}}); w.Code != http.StatusSeeOther {
		t.Fatalf("quit: %d %s", w.Code, w.Body.String())
	}
	expect(t, h.page("Alice", ""), `id="found"`)
}

// allianceID looks an alliance up by tag, to reach its foreign overview.
func (h *harness) allianceID(t *testing.T, tag string) string {
	t.Helper()
	rm, err := alliances.HandleByTagQuery(t.Context(), alliances.ByTagQuery{WorldID: h.world, Tag: tag})
	if err != nil {
		t.Fatal(err)
	}
	return rm.Data.AllianceID.String()
}

// stripTags is the page's text: the markup between its words removed.
func stripTags(page string) string {
	return regexp.MustCompile(`<[^>]*>`).ReplaceAllString(page, "")
}
