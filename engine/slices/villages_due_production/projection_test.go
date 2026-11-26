package villages_due_production

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"
	"time"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

func TestProductionIsNetOfPopulation(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	world, village := uuid.New(), uuid.New()
	layout := support.ResourceFieldLayout(3) // 4-4-4-6
	cropSlot, croplands := 0, 0
	for i, t := range layout {
		if t == support.Cropland {
			croplands++
			cropSlot = i + 1
		}
	}
	for _, event := range []cqrs.Event{
		&events.VillageCreated{WorldID: world, VillageID: village, ResourceFieldLayout: layout},
		// A Main Building at level 1 houses people; a Cropland raised to level 1 grows 5 instead of 2.
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, NewLevel: 1},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Cropland, Slot: cropSlot, NewLevel: 1},
	} {
		if err := handler.Handle(t.Context(), event); err != nil {
			t.Fatalf("Handle(%T): %v", event, err)
		}
	}

	if err := handler.Handle(t.Context(), &events.Tick{WorldID: world, TickCount: 1000}); err != nil {
		t.Fatal(err)
	}
	items, err := list.Claim(t.Context(), automationRequest())
	if err != nil || len(items) != 1 {
		t.Fatalf("Claim = %v, %v", items, err)
	}
	got := items[0].Item
	if got.CurrentTick != 1000 {
		t.Errorf("CurrentTick = %d, want 1000", got.CurrentTick)
	}
	wantPop := int64(support.Population(support.MainBuilding, 1))
	if got.Population() != wantPop {
		t.Errorf("Population = %d, want %d", got.Population(), wantPop)
	}
	wantCrop := int64((croplands-1)*2+5) - wantPop
	if prod := got.HourlyRate(); prod[3] != wantCrop || prod[0] != 8 {
		t.Errorf("HourlyRate = %v, want wood 8 and crop %d", prod, wantCrop)
	}
	// 8 wood per hour needs 450 seconds for a whole unit; the minimum
	// interval alone is not enough.
	if got.Due(MinProductionInterval) || !got.Due(450) {
		t.Errorf("Due: at %d = %v, at 450 = %v", MinProductionInterval, got.Due(MinProductionInterval), got.Due(450))
	}
}

func automationRequest() automation.ClaimRequest {
	return automation.ClaimRequest{MaxPerKey: 10, Lease: time.Minute}
}

func TestProcessingBuildingsRaiseProduction(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	world, village := uuid.New(), uuid.New()
	for _, event := range []cqrs.Event{
		&events.VillageCreated{WorldID: world, VillageID: village, ResourceFieldLayout: support.ResourceFieldLayout(3)},                            // 8/8/8/12
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Sawmill, Slot: 20, NewLevel: 5},   // +25% lumber
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.GrainMill, Slot: 21, NewLevel: 2}, // +10% crop
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Bakery, Slot: 22, NewLevel: 1},    // +5% crop
		&events.Tick{WorldID: world, TickCount: 1000},
	} {
		if err := handler.Handle(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	items, _ := list.Claim(t.Context(), automationRequest())
	if len(items) != 1 {
		t.Fatalf("claimed %d", len(items))
	}
	v := items[0].Item
	pop := v.Population()
	// 8 lumber + 25% = 10; 12 crop + 15% = 13.8 → 14, minus the population.
	if rate := v.HourlyRate(); rate[0] != 10 || rate[1] != 8 || rate[3] != 14-pop {
		t.Errorf("HourlyRate = %v (population %d)", rate, pop)
	}
}
