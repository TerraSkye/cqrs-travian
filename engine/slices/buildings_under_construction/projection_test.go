package buildings_under_construction

import (
	"cqrs-travian/engine/events"
	"testing"
	"time"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

func TestWorldEndedRemovesItsBuildings(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	ended, running := uuid.New(), uuid.New()

	for _, event := range []cqrs.Event{
		&events.BuildingQueued{WorldID: ended, VillageID: uuid.New(), QueueID: uuid.New(), Slot: 1},
		&events.BuildingQueued{WorldID: running, VillageID: uuid.New(), QueueID: uuid.New(), Slot: 1},
		&events.WorldEnded{WorldID: ended},
	} {
		if err := handler.Handle(t.Context(), event); err != nil {
			t.Fatalf("Handle(%T): %v", event, err)
		}
	}

	claimed, err := list.Claim(t.Context(), automation.ClaimRequest{MaxPerKey: 10, Lease: time.Minute})
	if err != nil {
		t.Fatalf("Claim: %v", err)
	}
	if len(claimed) != 1 || claimed[0].Item.WorldID != running {
		t.Fatalf("Claim = %+v, want only the building of the running world", claimed)
	}
}

// A job of the waiting loop is due after the job ahead, both on the same
// track; a reschedule moves it up.
func TestWaitingJobIsDueAfterTheJobAhead(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	w, v, ahead, waiting := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	due := func(tick int64) []int {
		t.Helper()
		if err := handler.Handle(t.Context(), &events.Tick{WorldID: w, TickCount: tick}); err != nil {
			t.Fatal(err)
		}
		claimed, _ := list.Claim(t.Context(), automation.ClaimRequest{MaxPerKey: 10, Lease: time.Nanosecond})
		time.Sleep(time.Millisecond)
		var levels []int
		for _, c := range claimed {
			levels = append(levels, c.Item.NewLevel)
		}
		return levels
	}
	for _, e := range []cqrs.Event{
		&events.BuildingQueued{WorldID: w, VillageID: v, QueueID: ahead, Slot: 1, ToLevel: 1, StartTick: 10, DurationTicks: 50},
		&events.BuildingQueued{WorldID: w, VillageID: v, QueueID: waiting, Slot: 1, ToLevel: 2, StartTick: 60, DurationTicks: 80, WaitsFor: ahead},
	} {
		if err := handler.Handle(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	if got := due(60); len(got) != 1 || got[0] != 1 {
		t.Fatalf("at 60: %v, want the job ahead", got)
	}
	// Both past due (a lagging processor): the waiting job is held back
	// until the job ahead is done, so the levels complete in order.
	if got := due(400); len(got) != 1 || got[0] != 1 {
		t.Fatalf("at 400 with the job ahead open: %v, want only the job ahead", got)
	}
	handler.Handle(t.Context(), &events.BuildingCompleted{WorldID: w, VillageID: v, QueueID: ahead, Slot: 1, NewLevel: 1})
	if got := due(400); len(got) != 1 || got[0] != 2 {
		t.Fatalf("at 400 after the job ahead: %v, want the waiting job", got)
	}
	handler.Handle(t.Context(), &events.BuildingRescheduled{WorldID: w, VillageID: v, QueueID: waiting, Slot: 1, ToLevel: 1, StartTick: 500, DurationTicks: 50})
	if got := due(549); len(got) != 0 {
		t.Errorf("rescheduled, at 549: %v", got)
	}
	if got := due(550); len(got) != 1 || got[0] != 1 {
		t.Errorf("rescheduled, at 550: %v", got)
	}
}
