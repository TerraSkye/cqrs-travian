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
