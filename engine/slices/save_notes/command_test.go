package save_notes

import (
	"strings"
	"testing"

	"cqrs-travian/engine/events"

	cqrs "github.com/terraskye/eventsourcing"
)

func TestSavingNotes(t *testing.T) {
	s := evolve(initialState(), &cqrs.Envelope{Event: &events.PlusAccountActivated{Feature: "plus", ExpiresTick: 100}})
	evts, err := decide(s, Command{Text: "farm 12|-3 at dawn", CurrentTick: 10})
	if err != nil || evts[0].(*events.PlayerNotesSaved).Text != "farm 12|-3 at dawn" {
		t.Fatalf("save: %v, %v", evts, err)
	}
	s = evolve(s, &cqrs.Envelope{Event: evts[0]})
	if again, err := decide(s, Command{Text: "farm 12|-3 at dawn", CurrentTick: 10}); err != nil || again != nil {
		t.Errorf("the same text again: %v, %v", again, err)
	}
	if _, err := decide(s, Command{Text: "after Plus", CurrentTick: 100}); err != ErrNoPlus {
		t.Errorf("after Plus ran out: %v", err)
	}
	if _, err := decide(initialState(), Command{Text: "x"}); err != ErrNoPlus {
		t.Errorf("never had Plus: %v", err)
	}
	if _, err := decide(s, Command{Text: strings.Repeat("é", MaxNotes+1), CurrentTick: 10}); err != ErrTooLong {
		t.Errorf("too long: %v", err)
	}
}
