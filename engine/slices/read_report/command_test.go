package read_report

import (
	"testing"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func fold(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func TestReadingAReport(t *testing.T) {
	battle, attacker, defender := uuid.New(), uuid.New(), uuid.New()
	evts, err := decide(fold(), Command{ReportID: battle, PlayerID: attacker, CurrentTick: 9})
	if err != nil || len(evts) != 1 {
		t.Fatalf("first reading: %v, %v", evts, err)
	}
	if r := evts[0].(*events.ReportRead); r.PlayerID != attacker || r.ReportID != battle || r.ReadAtTick != 9 {
		t.Errorf("ReportRead = %+v", r)
	}
	read := &events.ReportRead{ReportID: battle, PlayerID: attacker}
	if evts, _ := decide(fold(read), Command{ReportID: battle, PlayerID: attacker}); len(evts) != 0 {
		t.Errorf("a second reading emitted %v", evts)
	}
	// The other side's copy stays unread until its player opens it.
	if evts, _ := decide(fold(read), Command{ReportID: battle, PlayerID: defender}); len(evts) != 1 {
		t.Errorf("the defender's reading emitted %v", evts)
	}
}
