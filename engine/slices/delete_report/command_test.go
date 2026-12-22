package delete_report

import (
	"testing"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func TestDeletingAReport(t *testing.T) {
	report, attacker, defender := uuid.New(), uuid.New(), uuid.New()
	s := initialState()
	evts, err := decide(s, Command{ReportID: report, PlayerID: attacker})
	if err != nil || len(evts) != 1 || evts[0].(*events.ReportDeleted).PlayerID != attacker {
		t.Fatalf("first delete: %v, %v", evts, err)
	}
	s = evolve(s, &cqrs.Envelope{Event: evts[0]})
	if evts, _ := decide(s, Command{ReportID: report, PlayerID: attacker}); len(evts) != 0 {
		t.Errorf("a second delete emitted %v", evts)
	}
	if evts, _ := decide(s, Command{ReportID: report, PlayerID: defender}); len(evts) != 1 {
		t.Errorf("the defender's delete emitted %v", evts)
	}
}
