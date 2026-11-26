package troops_in_training

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"
	"time"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

func TestUnitsFinishOneByOneAndBatchesInTurn(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	world, village, first, second := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	apply := func(evts ...cqrs.Event) {
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatalf("Handle(%T): %v", e, err)
			}
		}
	}
	req := automation.ClaimRequest{MaxPerKey: 10, Lease: time.Minute}
	claim := func() []Batch {
		items, _ := list.Claim(t.Context(), req)
		var out []Batch
		for _, i := range items {
			out = append(out, i.Item)
		}
		return out
	}

	apply(
		&events.Tick{WorldID: world, TickCount: 100},
		&events.TroopTrainingQueued{WorldID: world, VillageID: village, QueueID: first, TroopType: support.Legionnaire, Amount: 3, DurationTicks: 10, BuildingSlot: 20},
		&events.TroopTrainingQueued{WorldID: world, VillageID: village, QueueID: second, TroopType: support.Praetorian, Amount: 2, DurationTicks: 10, BuildingSlot: 20},
		&events.Tick{WorldID: world, TickCount: 109},
	)
	if got := claim(); len(got) != 0 {
		t.Fatalf("claimed before the first unit: %+v", got)
	}
	apply(&events.Tick{WorldID: world, TickCount: 125})
	got := claim()
	if len(got) != 1 || got[0].QueueID != first || got[0].Due(got[0].CurrentTick) != 2 {
		t.Fatalf("at tick 125: %+v (two units of the first batch are done; the second batch starts at 130)", got)
	}
	apply(&events.TroopTrainingCompleted{WorldID: world, VillageID: village, QueueID: first, TroopType: support.Legionnaire, Amount: 2})
	apply(&events.Tick{WorldID: world, TickCount: 135})
	got = claim()
	if len(got) != 1 || got[0].QueueID != first || got[0].Due(135) != 1 {
		t.Fatalf("at tick 135 the first batch's last unit is due, got %+v", got)
	}
	apply(&events.TroopTrainingCompleted{WorldID: world, VillageID: village, QueueID: first, TroopType: support.Legionnaire, Amount: 1})
	// The second batch started at 130, when the first ended: its first
	// unit is done at 140, the second at 150.
	apply(&events.Tick{WorldID: world, TickCount: 140})
	got = claim()
	if len(got) != 1 || got[0].QueueID != second || got[0].Due(140) != 1 {
		t.Fatalf("second batch at tick 140: %+v", got)
	}
}
