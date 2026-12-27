package save_direct_links

import (
	"errors"
	"strings"
	"testing"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func apply(s state, evts ...cqrs.Event) state {
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func withPlus(until int64) state {
	return apply(initialState(), &events.PlusAccountActivated{Feature: "plus", ExpiresTick: until})
}

func TestSavingDirectLinks(t *testing.T) {
	player := uuid.New()
	s := withPlus(1000)
	cmd := Command{PlayerID: player, CurrentTick: 10, Links: []events.DirectLink{
		{Pos: 3, Name: " Map ", URL: " /w/karte "},
		{Pos: 1, Name: "Forum", URL: "https://forum.example/*"},
		{Pos: 2, Name: "half", URL: ""}, // dropped
		{Pos: 1, Name: "Second at 1", URL: "/w/dorf2"},
	}}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatal(err)
	}
	got := evts[0].(*events.DirectLinksSaved).Links
	want := []events.DirectLink{
		{Pos: 1, Name: "Forum", URL: "https://forum.example/*"},
		{Pos: 1, Name: "Second at 1", URL: "/w/dorf2"},
		{Pos: 3, Name: "Map", URL: "/w/karte"},
	}
	if len(got) != len(want) {
		t.Fatalf("links %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("link %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	s = apply(s, evts...)
	if again, err := decide(s, cmd); err != nil || again != nil {
		t.Errorf("the same list again: %v, %v", again, err)
	}
}

func TestDirectLinksNeedPlusExceptToRemove(t *testing.T) {
	saved := []events.DirectLink{{Pos: 1, Name: "a", URL: "/a"}, {Pos: 2, Name: "b", URL: "/b"}}
	s := apply(withPlus(100), &events.DirectLinksSaved{Links: saved})
	// Plus ran out at 100.
	if _, err := decide(s, Command{CurrentTick: 200, Links: append(saved, events.DirectLink{Pos: 3, Name: "c", URL: "/c"})}); !errors.Is(err, ErrNoPlus) {
		t.Errorf("adding without Plus: %v", err)
	}
	if _, err := decide(s, Command{CurrentTick: 200, Links: []events.DirectLink{{Pos: 1, Name: "renamed", URL: "/a"}}}); !errors.Is(err, ErrNoPlus) {
		t.Errorf("changing without Plus: %v", err)
	}
	evts, err := decide(s, Command{CurrentTick: 200, Links: saved[1:]})
	if err != nil || len(evts[0].(*events.DirectLinksSaved).Links) != 1 {
		t.Errorf("removing without Plus: %v, %v", evts, err)
	}
	if _, err := decide(initialState(), Command{Links: []events.DirectLink{{Name: "a", URL: "/a"}}}); !errors.Is(err, ErrNoPlus) {
		t.Errorf("never had Plus: %v", err)
	}
}

func TestDirectLinkRules(t *testing.T) {
	s := withPlus(1000)
	many := make([]events.DirectLink, MaxLinks+1)
	for i := range many {
		many[i] = events.DirectLink{Pos: i, Name: "x", URL: "/x"}
	}
	for name, c := range map[string]struct {
		links []events.DirectLink
		want  error
	}{
		"name":     {[]events.DirectLink{{Name: strings.Repeat("n", 31), URL: "/x"}}, ErrName},
		"url":      {[]events.DirectLink{{Name: "x", URL: strings.Repeat("u", 256)}}, ErrURL},
		"position": {[]events.DirectLink{{Pos: 1000, Name: "x", URL: "/x"}}, ErrPosition},
		"negative": {[]events.DirectLink{{Pos: -1, Name: "x", URL: "/x"}}, ErrPosition},
		"too many": {many, ErrTooManyLinks},
		"script":   {[]events.DirectLink{{Name: "x", URL: "JavaScript:alert(1)"}}, ErrScheme},
		"data":     {[]events.DirectLink{{Name: "x", URL: "data:text/html,hi*"}}, ErrScheme},
	} {
		if _, err := decide(s, Command{Links: c.links}); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
}
