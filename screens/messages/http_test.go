package messages

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/messages"
	"cqrs-travian/engine/slices/player_notes"
	"cqrs-travian/engine/slices/plus_features"
	"cqrs-travian/engine/slices/save_notes"
	"cqrs-travian/engine/slices/send_message"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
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
// the three projections it reads, and the send_message command handlers.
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
	cqrs.Register(commandBus, send_message.NewCommandHandler(es))
	cqrs.Register(commandBus, send_message.NewReadCommandHandler(es))
	cqrs.Register(commandBus, send_message.NewDeleteCommandHandler(es))
	cqrs.Register(commandBus, send_message.NewArchiveCommandHandler(es))
	cqrs.Register(commandBus, save_notes.NewCommandHandler(es))

	queryBus := cqrs.NewQueryBus()
	cqrs.RegisterQueryHandlerFunc(queryBus, active_session.HandleGetSessionQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, village_overview.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, messages.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, messages.HandleMessageQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, messages.HandlePlayerQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, plus_features.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, player_notes.HandleQuery)

	sessionProc := active_session.NewProjector()
	var runners []*projection.Runner
	for _, d := range []projection.Definition{
		{Name: active_session.ProjectionName, Handler: sessionProc, EventTypes: sessionProc.StreamFilter(), Reset: active_session.Reset},
		village_overview.NewProjection(),
		messages.NewProjection(),
		plus_features.NewProjection(),
		player_notes.NewProjection(),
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
	for _, name := range []string{active_session.ProjectionName, village_overview.ProjectionName, messages.ProjectionName, plus_features.ProjectionName, player_notes.ProjectionName} {
		if err := infra.WaitForProjectionAt(h.t.Context(), name, res.GlobalPosition); err != nil {
			h.t.Fatal(err)
		}
	}
}

// join adds a player with a capital village and logs them in.
func (h *harness) join(name string) uuid.UUID {
	player, village, session := uuid.New(), uuid.New(), uuid.New()
	h.append(h.world, &events.PlayerJoinedWorld{WorldID: h.world, PlayerID: player, VillageID: village, Username: name})
	h.append(village, &events.VillageCreated{WorldID: h.world, PlayerID: player, VillageID: village, Name: name + "'s village", IsCapital: true})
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

func (h *harness) get(as, query string) string {
	h.t.Helper()
	w := h.do(as, httptest.NewRequest("GET", "/"+h.world.String()+"/nachrichten"+query, nil))
	if w.Code != http.StatusOK {
		h.t.Fatalf("GET %s as %s: %d %s", query, as, w.Code, w.Body.String())
	}
	body, _ := io.ReadAll(w.Body)
	return string(body)
}

func (h *harness) post(as string, form url.Values) *httptest.ResponseRecorder {
	h.t.Helper()
	req := httptest.NewRequest("POST", "/"+h.world.String()+"/nachrichten", strings.NewReader(form.Encode()))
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

func TestNachrichten(t *testing.T) {
	h := newHarness(t)
	alice, bob := h.join("Alice"), h.join("Bob")
	_ = bob

	// Empty boxes.
	expect(t, h.get("Alice", ""), `id="textmenu"`, `class="messages"`, "There are no messages available.")
	expect(t, h.get("Alice", "?t=2"), "There are no sent messages available.")
	expect(t, h.get("Alice", "?t=1"), `id="receiver"`, `id="subject"`, `name="message"`, `value="m2"`)

	// An unknown recipient is refused on the form.
	w := h.post("Alice", url.Values{"ft": {"m2"}, "an": {"nobody"}, "be": {"Hi"}, "message": {"x"}})
	if w.Code != http.StatusOK {
		t.Fatalf("unknown recipient: %d", w.Code)
	}
	expect(t, w.Body.String(), "Name does not exist.", `value="nobody"`)

	// The profile's "Write message" opens the form addressed to the player.
	expect(t, h.get("Alice", "?t=1&id="+bob.String()), `name="an" id="receiver" value="Bob"`)

	// Alice writes Bob (by name, any case).
	w = h.post("Alice", url.Values{"ft": {"m2"}, "an": {"bob"}, "be": {""}, "message": {"hello\nthere"}})
	if w.Code != http.StatusFound || !strings.HasSuffix(w.Header().Get("Location"), "/nachrichten?t=2") {
		t.Fatalf("send: %d %s", w.Code, w.Header().Get("Location"))
	}
	sent := h.get("Alice", "?t=2")
	expect(t, sent, send_message.NoSubject, "(unread)", "/spieler?uid="+bob.String()+`">Bob</a></td>`)
	box, _ := messages.HandleQuery(t.Context(), messages.Query{PlayerID: alice})
	if len(box.Sent) != 1 {
		t.Fatalf("alice's sent = %+v", box.Sent)
	}
	id := box.Sent[0].MessageID.String()

	// Bob sees it new, reads it, and it is new no more on either side.
	expect(t, h.get("Bob", ""), "(new)", "/spieler?uid="+alice.String()+`">Alice</a></td>`, "?id="+id)
	read := h.get("Bob", "?id="+id)
	expect(t, read, `id="read_content"`, "hello<br />\nthere", `id="btn_reply"`, `value="m1"`)
	refuse(t, h.get("Bob", ""), "(new)")
	refuse(t, h.get("Alice", "?t=2"), "(unread)")

	// Alice opens her own copy: no Answer button there.
	refuse(t, h.get("Alice", "?t=2a&id="+id), `id="btn_reply"`)

	// Bob answers: the form is prefilled from the message.
	w = h.post("Bob", url.Values{"ft": {"m1"}, "id": {id}})
	if w.Code != http.StatusFound || !strings.HasSuffix(w.Header().Get("Location"), "/nachrichten?t=1&mid="+id) {
		t.Fatalf("answer: %d %s", w.Code, w.Header().Get("Location"))
	}
	expect(t, h.get("Bob", "?t=1&mid="+id), `value="Alice"`, `value="re1:`+send_message.NoSubject+`"`, "Reply: Alice", "hello")

	// A third player ticking the id is ignored, as the legacy's "target IN
	// (uid)" was: no error, and the message stays where it is.
	h.join("Carol")
	w = h.post("Carol", url.Values{"ft": {"m3"}, "delmsg": {"delete"}, "n1": {id}})
	if w.Code != http.StatusFound {
		t.Fatalf("stranger delete: %d %s", w.Code, w.Body.String())
	}
	expect(t, h.get("Bob", ""), "?id="+id)
	// A mangled id on Answer still lands on the write form.
	w = h.post("Bob", url.Values{"ft": {"m1"}, "id": {"<script>"}})
	if w.Code != http.StatusFound || !strings.HasSuffix(w.Header().Get("Location"), "/nachrichten") {
		t.Fatalf("answer with a bad id: %d %s", w.Code, w.Header().Get("Location"))
	}

	// Bob deletes it from his inbox; Alice still has it in her sent list.
	w = h.post("Bob", url.Values{"ft": {"m3"}, "delmsg": {"delete"}, "n1": {id}})
	if w.Code != http.StatusFound {
		t.Fatalf("delete: %d %s", w.Code, w.Body.String())
	}
	expect(t, h.get("Bob", ""), "There are no messages available.")
	expect(t, h.get("Alice", "?t=2"), "?t=2a&amp;id="+id)
	// And a stranger's URL shows nothing.
	refuse(t, h.get("Bob", "?id="+id), `id="read_content"`)

	// Alice deletes from the sent list and lands on it.
	w = h.post("Alice", url.Values{"ft": {"m4"}, "delmsg": {"delete"}, "n1": {id}})
	if w.Code != http.StatusFound || !strings.HasSuffix(w.Header().Get("Location"), "?t=2") {
		t.Fatalf("delete sent: %d %s", w.Code, w.Header().Get("Location"))
	}
	expect(t, h.get("Alice", "?t=2"), "There are no sent messages available.")
}

func TestPagingAndFlood(t *testing.T) {
	h := newHarness(t)
	alice, bob := h.join("Alice"), h.join("Bob")
	_ = alice
	// Eleven messages in the inbox: two pages, oldest first with ?o=1.
	for i := 0; i < 11; i++ {
		h.append(uuid.New(), &events.MessageSent{WorldID: h.world, MessageID: uuid.New(), SenderID: alice, RecipientID: bob, Subject: "m" + string(rune('a'+i)), SentAtTick: int64(i)})
	}
	first := h.get("Bob", "")
	expect(t, first, ">mk<", ">mb<", "s=10")
	refuse(t, first, ">ma<")
	expect(t, h.get("Bob", "?s=10"), ">ma<", "s=0")
	expect(t, h.get("Bob", "?o=1"), ">ma<", "s=10&amp;o=1")
	refuse(t, h.get("Bob", "?o=1"), ">mk<")

	// Alice sent all eleven within the last minute: the next one is refused.
	w := h.post("Alice", url.Values{"ft": {"m2"}, "an": {"Bob"}, "be": {"again"}, "message": {"x"}})
	if w.Code != http.StatusOK {
		t.Fatalf("flood: %d", w.Code)
	}
	expect(t, w.Body.String(), send_message.ErrTooManyMessages.Error())
}

// TestBBCode reads a message written with BBCode, and previews one.
func TestBBCode(t *testing.T) {
	h := newHarness(t)
	alice := h.join("Alice")
	h.join("Bob")
	// BBCode: tags become markup, what the player wrote stays text.
	h.post("Alice", url.Values{"ft": {"m2"}, "an": {"Bob"}, "be": {"bb"}, "message": {"[b]100[/b][i] :) <script>"}})
	box, _ := messages.HandleQuery(t.Context(), messages.Query{PlayerID: alice})
	bb := h.get("Bob", "?id="+box.Sent[0].MessageID.String())
	expect(t, bb, `<b>100</b><img src="/assets/img/x.gif" class="r3" title="Iron" alt="Iron"> <img class="smiley happy"`, "&lt;script&gt;")
	refuse(t, bb, "<script>")
	// The write form's preview renders the same.
	req := httptest.NewRequest("POST", "/"+h.world.String()+"/ajax.php?f=bb", strings.NewReader(url.Values{"text": {"[u]x[/u]<b>"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	expect(t, h.do("Alice", req).Body.String(), `"text":"\u003cu\u003ex\u003c/u\u003e\u0026lt;b\u0026gt;"`)

}

// The Plus tabs: Archive and Notes appear with a running Plus account;
// the inbox's Archive button moves ticked messages to the archive, whose
// Back moves them home again; the notes are saved.
func TestPlusArchiveAndNotes(t *testing.T) {
	h := newHarness(t)
	alice, bob := h.join("Alice"), h.join("Bob")
	first, second := uuid.New(), uuid.New()
	h.append(first, &events.MessageSent{WorldID: h.world, MessageID: first, SenderID: alice, RecipientID: bob, Subject: "first", SentAtTick: 1})
	h.append(second, &events.MessageSent{WorldID: h.world, MessageID: second, SenderID: alice, RecipientID: bob, Subject: "second", SentAtTick: 2})

	// Without Plus: no tabs, no button; the notes cannot be saved.
	refuse(t, h.get("Bob", ""), "?t=3", "?t=4", `id="btn_archiv"`)
	w := h.post("Bob", url.Values{"ft": {"m6"}, "notizen": {"x"}})
	expect(t, w.Body.String(), save_notes.ErrNoPlus.Error())

	h.append(bob, &events.PlusAccountActivated{WorldID: h.world, PlayerID: bob, Feature: support.PlusAccount, ExpiresTick: 1 << 40})
	expect(t, h.get("Bob", ""), "?t=3", "?t=4", `id="btn_archiv"`, `id="s10"`)

	// Archive the first.
	if w := h.post("Bob", url.Values{"ft": {"m3"}, "archive": {"Archive"}, "n1": {first.String()}}); w.Code != http.StatusFound {
		t.Fatalf("archive: %d %s", w.Code, w.Body)
	}
	inbox := h.get("Bob", "")
	expect(t, inbox, ">second<")
	refuse(t, inbox, ">first<")
	archive := h.get("Bob", "?t=3")
	expect(t, archive, ">first<", `value="m5"`, `id="btn_back"`)
	refuse(t, archive, ">second<")

	// Back to the inbox.
	if w := h.post("Bob", url.Values{"ft": {"m5"}, "start": {"Back"}, "n1": {first.String()}}); w.Code != http.StatusFound || w.Header().Get("Location") != "/"+h.world.String()+"/nachrichten" {
		t.Fatalf("back: %d %s", w.Code, w.Header().Get("Location"))
	}
	expect(t, h.get("Bob", ""), ">first<", ">second<")
	expect(t, h.get("Bob", "?t=3"), "There are no messages available in the archive.")

	// Deleting from the archive stays on the archive.
	h.post("Bob", url.Values{"ft": {"m3"}, "archive": {"Archive"}, "n1": {second.String()}})
	if w := h.post("Bob", url.Values{"ft": {"m5"}, "delmsg": {"delete"}, "n1": {second.String()}}); !strings.HasSuffix(w.Header().Get("Location"), "?t=3") {
		t.Errorf("delete from the archive goes to %s", w.Header().Get("Location"))
	}
	refuse(t, h.get("Bob", "?t=3"), ">second<")

	// The notes.
	if w := h.post("Bob", url.Values{"ft": {"m6"}, "notizen": {"farm <12|-3>"}}); w.Code != http.StatusFound {
		t.Fatalf("notes: %d %s", w.Code, w.Body)
	}
	expect(t, h.get("Bob", "?t=4"), `<textarea name="notizen" id="notice">farm &lt;12|-3&gt;</textarea>`)
	// Alice has no Plus: no notes tab.
	expect(t, h.get("Alice", "?t=4"), "There are no messages available.")
}
