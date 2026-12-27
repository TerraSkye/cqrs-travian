package archive_report

import (
	"testing"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func apply(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func TestArchivingAReport(t *testing.T) {
	report, attacker, defender := uuid.New(), uuid.New(), uuid.New()
	archive := Command{ReportID: report, PlayerID: attacker, Archive: true, Plus: true}
	evts, err := decide(apply(), archive)
	if err != nil || len(evts) != 1 {
		t.Fatalf("archive: %v, %v", evts, err)
	}
	s := apply(evts...)
	if again, err := decide(s, archive); err != nil || again != nil {
		t.Errorf("twice: %v, %v", again, err)
	}
	// The defender's copy is its own.
	if evts, err := decide(s, Command{ReportID: report, PlayerID: defender, Archive: true, Plus: true}); err != nil || len(evts) != 1 {
		t.Errorf("the other side: %v, %v", evts, err)
	}
	// Back without Plus.
	evts, err = decide(s, Command{ReportID: report, PlayerID: attacker})
	if err != nil || len(evts) != 1 {
		t.Fatalf("back: %v, %v", evts, err)
	}
	if _, ok := evts[0].(*events.ReportUnarchived); !ok {
		t.Errorf("back: %T", evts[0])
	}
	if _, err := decide(apply(), Command{ReportID: report, PlayerID: attacker, Archive: true}); err != ErrNoPlus {
		t.Errorf("without Plus: %v", err)
	}
	deleted := apply(&events.ReportDeleted{ReportID: report, PlayerID: attacker})
	if _, err := decide(deleted, archive); err != ErrDeleted {
		t.Errorf("deleted: %v", err)
	}
}
