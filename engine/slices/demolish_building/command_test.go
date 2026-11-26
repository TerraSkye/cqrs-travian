package demolish_building

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	testWorldID   = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	testVillageID = uuid.MustParse("00000000-0000-0000-0000-000000000002")
	testPlayerID  = uuid.MustParse("00000000-0000-0000-0000-000000000003")
	otherPlayerID = uuid.MustParse("00000000-0000-0000-0000-000000000004")
	testDemoID    = uuid.MustParse("00000000-0000-0000-0000-000000000005")
	mainBuildSlot = 26
	targetSlot    = 27
)

func applyEvents(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func villageWithMainBuildingAndTarget(mbLevel, targetLevel int, targetType support.BuildingType) state {
	return applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Tribe: support.Gual},
		&events.BuildingCompleted{VillageID: testVillageID, Slot: mainBuildSlot, BuildingType: support.MainBuilding, NewLevel: mbLevel},
		&events.BuildingCompleted{VillageID: testVillageID, Slot: targetSlot, BuildingType: targetType, NewLevel: targetLevel},
	)
}

func TestDemolishBuilding_HappyPath(t *testing.T) {
	s := villageWithMainBuildingAndTarget(10, 5, support.Warehouse)

	cmd := DemolishBuildingCommand{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Slot: targetSlot}
	evts, err := decideDemolish(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evts))
	}

	queued, ok := evts[0].(*events.BuildingDemolitionQueued)
	if !ok {
		t.Fatalf("expected BuildingDemolitionQueued, got %T", evts[0])
	}
	if queued.FromLevel != 5 || queued.ToLevel != 4 {
		t.Errorf("expected level 5->4, got %d->%d", queued.FromLevel, queued.ToLevel)
	}
	if queued.BuildingType != support.Warehouse {
		t.Errorf("expected Warehouse, got %v", queued.BuildingType)
	}
	if queued.DurationTicks <= 0 {
		t.Errorf("expected positive duration, got %d", queued.DurationTicks)
	}
}

func TestDemolishBuilding_Guard_VillageNotFound(t *testing.T) {
	s := initialState()
	cmd := DemolishBuildingCommand{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Slot: targetSlot}
	_, err := decideDemolish(s, cmd)
	if err != ErrVillageNotFound {
		t.Fatalf("expected ErrVillageNotFound, got %v", err)
	}
}

func TestDemolishBuilding_Guard_NotVillageOwner(t *testing.T) {
	s := villageWithMainBuildingAndTarget(10, 5, support.Warehouse)
	cmd := DemolishBuildingCommand{WorldID: testWorldID, VillageID: testVillageID, PlayerID: otherPlayerID, Slot: targetSlot}
	_, err := decideDemolish(s, cmd)
	if err != ErrNotVillageOwner {
		t.Fatalf("expected ErrNotVillageOwner, got %v", err)
	}
}

func TestDemolishBuilding_Guard_MainBuildingTooLow(t *testing.T) {
	s := villageWithMainBuildingAndTarget(9, 5, support.Warehouse)
	cmd := DemolishBuildingCommand{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Slot: targetSlot}
	_, err := decideDemolish(s, cmd)
	if err != ErrMainBuildingTooLow {
		t.Fatalf("expected ErrMainBuildingTooLow, got %v", err)
	}
}

func TestDemolishBuilding_Guard_InvalidSlot(t *testing.T) {
	s := villageWithMainBuildingAndTarget(10, 5, support.Warehouse)
	cmd := DemolishBuildingCommand{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Slot: 5} // resource field slot
	_, err := decideDemolish(s, cmd)
	if err != ErrInvalidSlot {
		t.Fatalf("expected ErrInvalidSlot, got %v", err)
	}
}

func TestDemolishBuilding_Guard_BuildingNotFound(t *testing.T) {
	s := villageWithMainBuildingAndTarget(10, 0, support.Warehouse) // level 0 = not built
	cmd := DemolishBuildingCommand{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Slot: targetSlot}
	_, err := decideDemolish(s, cmd)
	if err != ErrBuildingNotFound {
		t.Fatalf("expected ErrBuildingNotFound, got %v", err)
	}
}

func TestDemolishBuilding_Guard_SlotBusy(t *testing.T) {
	s := villageWithMainBuildingAndTarget(10, 5, support.Warehouse)
	s = evolve(s, &cqrs.Envelope{Event: &events.BuildingQueued{VillageID: testVillageID, Slot: targetSlot}})

	cmd := DemolishBuildingCommand{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Slot: targetSlot}
	_, err := decideDemolish(s, cmd)
	if err != ErrSlotBusy {
		t.Fatalf("expected ErrSlotBusy, got %v", err)
	}
}

func TestDemolishBuilding_Guard_DemolitionAlreadyInProgress(t *testing.T) {
	s := villageWithMainBuildingAndTarget(10, 5, support.Warehouse)
	s = evolve(s, &cqrs.Envelope{Event: &events.BuildingDemolitionQueued{
		VillageID: testVillageID, DemolitionID: testDemoID, Slot: mainBuildSlot,
	}})

	cmd := DemolishBuildingCommand{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Slot: targetSlot}
	_, err := decideDemolish(s, cmd)
	if err != ErrDemolitionAlreadyInProgress {
		t.Fatalf("expected ErrDemolitionAlreadyInProgress, got %v", err)
	}
}

func TestCompleteDemolition_HappyPath(t *testing.T) {
	s := villageWithMainBuildingAndTarget(10, 5, support.Warehouse)
	s = evolve(s, &cqrs.Envelope{Event: &events.BuildingDemolitionQueued{
		VillageID: testVillageID, DemolitionID: testDemoID, Slot: targetSlot, BuildingType: support.Warehouse, FromLevel: 5, ToLevel: 4,
	}})

	cmd := CompleteDemolitionCommand{WorldID: testWorldID, VillageID: testVillageID, DemolitionID: testDemoID, Slot: targetSlot, BuildingType: support.Warehouse, NewLevel: 4}
	evts, err := decideCompleteDemolition(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evts))
	}
	demolished, ok := evts[0].(*events.BuildingDemolished)
	if !ok {
		t.Fatalf("expected BuildingDemolished, got %T", evts[0])
	}
	if demolished.ToLevel != 4 || demolished.FromLevel != 5 {
		t.Errorf("expected 5->4, got %d->%d", demolished.FromLevel, demolished.ToLevel)
	}
}

func TestCompleteDemolition_Idempotent(t *testing.T) {
	s := villageWithMainBuildingAndTarget(10, 5, support.Warehouse)
	s = evolve(s, &cqrs.Envelope{Event: &events.BuildingDemolitionQueued{
		VillageID: testVillageID, DemolitionID: testDemoID, Slot: targetSlot, BuildingType: support.Warehouse, FromLevel: 5, ToLevel: 4,
	}})
	s = evolve(s, &cqrs.Envelope{Event: &events.BuildingDemolished{
		VillageID: testVillageID, DemolitionID: testDemoID, Slot: targetSlot, BuildingType: support.Warehouse, FromLevel: 5, ToLevel: 4,
	}})

	cmd := CompleteDemolitionCommand{WorldID: testWorldID, VillageID: testVillageID, DemolitionID: testDemoID, Slot: targetSlot, BuildingType: support.Warehouse, NewLevel: 4}
	evts, err := decideCompleteDemolition(s, cmd)
	if err != nil {
		t.Fatalf("expected no error (idempotent no-op), got %v", err)
	}
	if evts != nil {
		t.Fatalf("expected no events, got %v", evts)
	}
}

func TestCompleteDemolition_Guard_NotFound(t *testing.T) {
	s := villageWithMainBuildingAndTarget(10, 5, support.Warehouse)
	cmd := CompleteDemolitionCommand{WorldID: testWorldID, VillageID: testVillageID, DemolitionID: testDemoID, Slot: targetSlot, BuildingType: support.Warehouse, NewLevel: 4}
	_, err := decideCompleteDemolition(s, cmd)
	if err != ErrDemolitionNotFound {
		t.Fatalf("expected ErrDemolitionNotFound, got %v", err)
	}
}

func TestCancelDemolition(t *testing.T) {
	s := villageWithMainBuildingAndTarget(10, 3, support.Cranny)
	s = evolve(s, &cqrs.Envelope{Event: &events.BuildingDemolitionQueued{WorldID: testWorldID, VillageID: testVillageID, DemolitionID: testDemoID, Slot: targetSlot, BuildingType: support.Cranny, FromLevel: 3, ToLevel: 2}})

	if _, err := decideCancelDemolition(s, CancelDemolitionCommand{WorldID: testWorldID, VillageID: testVillageID, PlayerID: otherPlayerID, DemolitionID: testDemoID}); err != ErrNotVillageOwner {
		t.Fatalf("other player: %v", err)
	}
	if _, err := decideCancelDemolition(s, CancelDemolitionCommand{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, DemolitionID: uuid.New()}); err != ErrDemolitionNotFound {
		t.Fatalf("unknown demolition: %v", err)
	}
	evts, err := decideCancelDemolition(s, CancelDemolitionCommand{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, DemolitionID: testDemoID})
	if err != nil || len(evts) != 1 {
		t.Fatalf("cancel: %v, %v", evts, err)
	}
	cancelled := evts[0].(*events.BuildingDemolitionCancelled)
	if cancelled.Slot != targetSlot || cancelled.BuildingType != support.Cranny {
		t.Fatalf("cancelled = %+v", cancelled)
	}
	// After the cancellation another demolition may start, and completing
	// the cancelled one is refused.
	s = evolve(s, &cqrs.Envelope{Event: cancelled})
	if _, err := decideDemolish(s, DemolishBuildingCommand{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Slot: targetSlot}); err != nil {
		t.Fatalf("demolish after cancel: %v", err)
	}
	if _, err := decideCompleteDemolition(s, CompleteDemolitionCommand{WorldID: testWorldID, VillageID: testVillageID, DemolitionID: testDemoID, Slot: targetSlot, BuildingType: support.Cranny, NewLevel: 2}); err != ErrDemolitionNotFound {
		t.Fatalf("complete after cancel: %v", err)
	}
}
