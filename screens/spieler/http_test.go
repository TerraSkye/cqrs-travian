package spieler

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
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/change_profile"
	"cqrs-travian/engine/slices/direct_links"
	"cqrs-travian/engine/slices/player_medals"
	"cqrs-travian/engine/slices/player_profiles"
	"cqrs-travian/engine/slices/player_villages"
	"cqrs-travian/engine/slices/plus_features"
	"cqrs-travian/engine/slices/rename_village"
	"cqrs-travian/engine/slices/save_direct_links"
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
	cqrs.RegisterQueryHandlerFunc(queryBus, player_profiles.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, direct_links.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, plus_features.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, player_medals.HandleQuery)
	commandBus := cqrs.NewCommandBus(100, 2)
	t.Cleanup(commandBus.Stop)
	cqrs.Register(commandBus, change_profile.NewCommandHandler(es))
	cqrs.Register(commandBus, rename_village.NewCommandHandler(es))
	cqrs.Register(commandBus, save_direct_links.NewCommandHandler(es))

	sessionProc, mapProc := active_session.NewProjector(), world_map.NewProjector()
	defs := []projection.Definition{
		{Name: active_session.ProjectionName, Handler: sessionProc, EventTypes: sessionProc.StreamFilter(), Reset: active_session.Reset},
		{Name: world_map.ProjectionName, Handler: mapProc, EventTypes: mapProc.StreamFilter(), Reset: world_map.Reset},
		village_overview.NewProjection(),
		statistics.NewProjection(),
		player_villages.NewProjection(),
		alliances.NewProjection(),
		player_profiles.NewProjection(),
		direct_links.NewProjection(),
		plus_features.NewProjection(),
		player_medals.NewProjection(),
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

	// Her profile's form: the village names to rename, the profile to fill.
	doc = get("?s=1")
	ins := doc.ByID("edit").Inputs()
	if v, _ := ins["dname0"].Attr("value"); v != "Alpha" {
		t.Errorf("dname0 = %q", v)
	}
	if href, _ := doc.ByID("textmenu").All("a", "")[1].Attr("href"); !strings.HasSuffix(href, "/spieler?s=1") {
		t.Errorf("Profile tab %q", href)
	}
	post := func(form url.Values) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest("POST", "/"+w.String()+"/spieler", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(&http.Cookie{Name: infra.CookieName(w.String()), Value: session.String()})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	// A birthday that is no date stays on the form with the message.
	rec := post(url.Values{"ft": {"p1"}, "tag": {"31"}, "monat": {"2"}, "jahr": {"1990"}, "dname0": {"Alpha"}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), change_profile.ErrBirthday.Error()) {
		t.Errorf("bad birthday: %d", rec.Code)
	}
	rec = post(url.Values{"ft": {"p1"}, "tag": {"1"}, "monat": {"1"}, "jahr": {"1990"}, "mw": {"2"}, "ort": {"Utrecht"}, "be1": {"Big <b>text</b>\nline two"}, "be2": {"Small note"}, "dname0": {"Alpha Prime"}})
	if rec.Code != http.StatusFound || !strings.HasSuffix(rec.Header().Get("Location"), "/spieler?uid="+alice.String()) {
		t.Fatalf("save: %d %s", rec.Code, rec.Body)
	}
	doc = get("")
	details := strings.Join(strings.Fields(doc.ByID("profile").Text()), " ")
	for _, want := range []string{"GenderFemale", "LocationUtrecht", "Small note", "Big <b>text</b>", "Age"} {
		if !strings.Contains(details, want) {
			t.Errorf("profile lacks %q: %s", want, details)
		}
	}
	if !strings.Contains(doc.ByID("villages").Text(), "Alpha Prime") {
		t.Errorf("not renamed: %s", doc.ByID("villages").Text())
	}

	// Her medals: listed on the form with their BB codes, newest first;
	// a code in a description shows the medal (once), another's code
	// stays text.
	appendAll(events.MedalStream(w), &events.MedalsAwarded{WorldID: w, Week: 1, Medals: []events.Medal{
		{ID: 1, PlayerID: alice, Category: 1, Place: 2, Points: "75", Img: "t2_2"},
		{ID: 2, PlayerID: bob, Category: 2, Place: 1, Points: "9", Img: "t3_1"},
		{ID: 3, PlayerID: alice, Category: 5, Points: "", Img: "t220_1"},
	}})
	if rec := post(url.Values{"ft": {"p1"}, "be1": {"[#1] [#1] [#2]"}, "be2": {"<[#3]>"}, "dname0": {"Alpha Prime"}}); rec.Code != http.StatusFound {
		t.Fatalf("save the codes: %d", rec.Code)
	}
	form := get("?s=1").ByID("content").All("table", "tbg")[0]
	var medals []string
	for _, tr := range form.All("tr", "")[2:] {
		var cells []string
		for _, td := range tr.All("td", "") {
			cells = append(cells, strings.TrimSpace(td.Text()))
		}
		medals = append(medals, strings.Join(cells, "/"))
	}
	if want := []string{"Top 10 of both Attackers and Defenders/0/1/[#3]", "Attacker of the Week/2/1/[#1]", "Beginners Protection///[#0]"}; strings.Join(medals, "|") != strings.Join(want, "|") {
		t.Errorf("medal table %q", medals)
	}
	desc := get("").ByID("profile")
	imgs := desc.All("img", "")
	if len(imgs) != 2 {
		t.Fatalf("%d medal images, want 2", len(imgs))
	}
	if src, _ := imgs[0].Attr("src"); src != "/assets/gpack/travian_default/img/t/t220_1.jpg" {
		t.Errorf("the note's medal %q", src)
	}
	if hover, _ := imgs[1].Attr("onmousemove"); !strings.Contains(hover, "<td>Attackers of the Week</td>") || !strings.Contains(hover, "<td>Rank:</td><td>2</td>") || !strings.Contains(hover, "<td>Points:</td><td>75</td>") {
		t.Errorf("the description's medal %q", hover)
	}
	if text := desc.Text(); !strings.Contains(text, "[#1] [#2]") || !strings.Contains(text, "<") {
		t.Errorf("the codes left as text: %s", text)
	}

	// Her preferences: the direct links, disabled without Plus; a link
	// she cannot add without it.
	doc = get("?s=2")
	if href, _ := doc.ByID("textmenu").All("a", "")[2].Attr("href"); !strings.HasSuffix(href, "/spieler?s=2") {
		t.Errorf("Preferences tab %q", href)
	}
	ins = doc.ByID("links").Inputs()
	if _, disabled := ins["linkname0"].Attr("disabled"); !disabled {
		t.Error("the links are editable without Plus")
	}
	if v, _ := ins["nr0"].Attr("value"); v != "1" {
		t.Errorf("the new row is numbered %q, want 1", v)
	}
	links := url.Values{"ft": {"p2"},
		"nr0": {"2"}, "linkname0": {"Forum"}, "linkziel0": {"https://forum.example/*"},
		"nr1": {"1"}, "linkname1": {"Map"}, "linkziel1": {"/w/karte"},
		"nr2": {""}, "linkname2": {"no number"}, "linkziel2": {"/x"},
	}
	if rec := post(links); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), save_direct_links.ErrNoPlus.Error()) {
		t.Errorf("links without Plus: %d", rec.Code)
	}
	appendAll(alice, &events.PlusAccountActivated{WorldID: w, PlayerID: alice, Feature: support.PlusAccount, ExpiresTick: 1 << 40})
	if rec := post(links); rec.Code != http.StatusFound || !strings.HasSuffix(rec.Header().Get("Location"), "/spieler?s=2") {
		t.Fatalf("links: %d %s", rec.Code, rec.Body)
	}
	doc = get("?s=2")
	ins = doc.ByID("links").Inputs()
	for name, want := range map[string]string{"linkname0": "Map", "nr1": "2", "linkname1": "Forum", "nr2": "3", "linkname2": ""} {
		if v, _ := ins[name].Attr("value"); v != want {
			t.Errorf("%s = %q, want %q", name, v, want)
		}
	}
	if _, disabled := ins["linkname0"].Attr("disabled"); disabled {
		t.Error("the links are disabled with Plus")
	}
	// The delete link of the first takes it off.
	req := httptest.NewRequest("GET", "/"+w.String()+"/spieler?s=2&del=0", nil)
	req.AddCookie(&http.Cookie{Name: infra.CookieName(w.String()), Value: session.String()})
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	if v, _ := get("?s=2").ByID("links").Inputs()["linkname0"].Attr("value"); v != "Forum" {
		t.Errorf("after deleting Map the first link is %q", v)
	}

	// Nobody's.
	req = httptest.NewRequest("GET", "/"+w.String()+"/spieler?uid="+uuid.NewString(), nil)
	req.AddCookie(&http.Cookie{Name: infra.CookieName(w.String()), Value: session.String()})
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown player: %d", rec.Code)
	}
}
