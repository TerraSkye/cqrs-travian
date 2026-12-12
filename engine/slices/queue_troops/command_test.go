package queue_troops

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
)

func applyEvents(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

// villageWithBarracks returns events to set up a village with a level-1 Barracks at slot 22.
func villageWithBarracks(tribe support.Tribe) []cqrs.Event {
	return []cqrs.Event{
		&events.VillageCreated{
			WorldID:   testWorldID,
			VillageID: testVillageID,
			PlayerID:  testPlayerID,
			Tribe:     tribe,
		},
		&events.BuildingCompleted{
			WorldID:      testWorldID,
			VillageID:    testVillageID,
			Slot:         22,
			BuildingType: support.Barracks,
			NewLevel:     1,
		},
	}
}

// villageWithStable returns events to set up a village with a level-2 Stable at slot 23.
func villageWithStable(tribe support.Tribe) []cqrs.Event {
	return []cqrs.Event{
		&events.VillageCreated{
			WorldID:   testWorldID,
			VillageID: testVillageID,
			PlayerID:  testPlayerID,
			Tribe:     tribe,
		},
		&events.BuildingCompleted{
			WorldID:      testWorldID,
			VillageID:    testVillageID,
			Slot:         23,
			BuildingType: support.Stable,
			NewLevel:     2,
		},
	}
}

func TestQueueTroops_HappyPath_Infantry(t *testing.T) {
	s := applyEvents(villageWithBarracks(support.Roman)...)

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		TroopType:    support.Legionnaire,
		Amount:       3,
		BuildingSlot: 22,
	}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 2 {
		t.Fatalf("expected 2 events, got %d", len(evts))
	}

	queued, ok := evts[0].(*events.TroopTrainingQueued)
	if !ok {
		t.Fatalf("expected TroopTrainingQueued, got %T", evts[0])
	}
	if queued.TroopType != support.Legionnaire {
		t.Errorf("expected Legionnaire, got %v", queued.TroopType)
	}
	if queued.Amount != 3 {
		t.Errorf("expected amount 3, got %d", queued.Amount)
	}
	// Legionnaire wood cost = 120 per unit, 3 units = 360
	if queued.Cost[0] != 360 {
		t.Errorf("expected wood cost 360, got %d", queued.Cost[0])
	}
	// Level-1 Barracks: attri=100%, time = 1 * 1600 = 1600 seconds per unit
	if queued.DurationTicks != 1600 {
		t.Errorf("expected DurationTicks 1600, got %d", queued.DurationTicks)
	}
	if queued.BuildingSlot != 22 {
		t.Errorf("expected slot 22, got %d", queued.BuildingSlot)
	}

	if _, ok := evts[1].(*events.ResourcesConsumed); !ok {
		t.Fatalf("expected ResourcesConsumed, got %T", evts[1])
	}
}

func TestQueueTroops_HappyPath_Cavalry_Level2Stable(t *testing.T) {
	s := applyEvents(villageWithStable(support.Roman)...)

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		TroopType:    support.EquitesLegati,
		Amount:       1,
		BuildingSlot: 23,
	}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 2 {
		t.Fatalf("expected 2 events, got %d", len(evts))
	}

	queued := evts[0].(*events.TroopTrainingQueued)
	// Level-2 Stable: attri=90%, EquitesLegati base time=1360, 0.9*1360=1224
	if queued.DurationTicks != 1224 {
		t.Errorf("expected DurationTicks 1224, got %d", queued.DurationTicks)
	}
}

func TestQueueTroops_HappyPath_Teuton(t *testing.T) {
	s := applyEvents(villageWithBarracks(support.Teutons)...)

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		TroopType:    support.Clubswinger,
		Amount:       5,
		BuildingSlot: 22,
	}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 2 {
		t.Fatalf("expected 2 events, got %d", len(evts))
	}

	queued := evts[0].(*events.TroopTrainingQueued)
	// Clubswinger wood=95 * 5 = 475
	if queued.Cost[0] != 475 {
		t.Errorf("expected wood 475, got %d", queued.Cost[0])
	}
}

func TestQueueTroops_Guard_VillageNotFound(t *testing.T) {
	s := initialState()

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		TroopType:    support.Legionnaire,
		Amount:       1,
		BuildingSlot: 22,
	}

	_, err := decide(s, cmd)
	if err != ErrVillageNotFound {
		t.Fatalf("expected ErrVillageNotFound, got %v", err)
	}
}

func TestQueueTroops_Guard_NotVillageOwner(t *testing.T) {
	s := applyEvents(villageWithBarracks(support.Roman)...)

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     otherPlayerID,
		TroopType:    support.Legionnaire,
		Amount:       1,
		BuildingSlot: 22,
	}

	_, err := decide(s, cmd)
	if err != ErrNotVillageOwner {
		t.Fatalf("expected ErrNotVillageOwner, got %v", err)
	}
}

func TestQueueTroops_Guard_InvalidAmount(t *testing.T) {
	s := applyEvents(villageWithBarracks(support.Roman)...)

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		TroopType:    support.Legionnaire,
		Amount:       0,
		BuildingSlot: 22,
	}

	_, err := decide(s, cmd)
	if err != ErrInvalidAmount {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}
}

func TestQueueTroops_Guard_InvalidTroopType(t *testing.T) {
	s := applyEvents(villageWithBarracks(support.Roman)...)

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		TroopType:    support.Rat, // nature troop, not trainable
		Amount:       1,
		BuildingSlot: 22,
	}

	_, err := decide(s, cmd)
	if err != ErrInvalidTroopType {
		t.Fatalf("expected ErrInvalidTroopType, got %v", err)
	}
}

func TestQueueTroops_Guard_WrongTribe(t *testing.T) {
	// Roman village trying to train Teuton unit
	s := applyEvents(villageWithBarracks(support.Roman)...)

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		TroopType:    support.Clubswinger, // Teuton unit
		Amount:       1,
		BuildingSlot: 22,
	}

	_, err := decide(s, cmd)
	if err != ErrWrongTribe {
		t.Fatalf("expected ErrWrongTribe, got %v", err)
	}
}

func TestQueueTroops_Guard_InvalidBuildingSlot(t *testing.T) {
	s := applyEvents(villageWithBarracks(support.Roman)...)

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		TroopType:    support.Legionnaire,
		Amount:       1,
		BuildingSlot: 5, // resource field slot, invalid for buildings
	}

	_, err := decide(s, cmd)
	if err != ErrInvalidBuildingSlot {
		t.Fatalf("expected ErrInvalidBuildingSlot, got %v", err)
	}
}

func TestQueueTroops_Guard_BuildingNotBuilt(t *testing.T) {
	// Village exists but no Barracks built at slot 22
	s := applyEvents(&events.VillageCreated{
		WorldID:   testWorldID,
		VillageID: testVillageID,
		PlayerID:  testPlayerID,
		Tribe:     support.Roman,
	})

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		TroopType:    support.Legionnaire,
		Amount:       1,
		BuildingSlot: 22,
	}

	_, err := decide(s, cmd)
	if err != ErrBuildingNotBuilt {
		t.Fatalf("expected ErrBuildingNotBuilt, got %v", err)
	}
}

func TestQueueTroops_Guard_WrongTrainingBuilding(t *testing.T) {
	// Stable at slot 22, but trying to train infantry (needs Barracks)
	s := applyEvents(
		&events.VillageCreated{
			WorldID:   testWorldID,
			VillageID: testVillageID,
			PlayerID:  testPlayerID,
			Tribe:     support.Roman,
		},
		&events.BuildingCompleted{
			WorldID:      testWorldID,
			VillageID:    testVillageID,
			Slot:         22,
			BuildingType: support.Stable,
			NewLevel:     1,
		},
	)

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		TroopType:    support.Legionnaire, // infantry, needs Barracks not Stable
		Amount:       1,
		BuildingSlot: 22,
	}

	_, err := decide(s, cmd)
	if err != ErrWrongTrainingBuilding {
		t.Fatalf("expected ErrWrongTrainingBuilding, got %v", err)
	}
}

func TestQueueTroops_Guard_InsufficientResources(t *testing.T) {
	s := applyEvents(villageWithBarracks(support.Roman)...)
	// Drain all resources
	s = evolve(s, &cqrs.Envelope{Event: &events.ResourcesConsumed{
		WorldID:   testWorldID,
		VillageID: testVillageID,
		Amount:    support.Resources{750, 750, 750, 750},
		Reason:    "test",
	}})

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		TroopType:    support.Legionnaire,
		Amount:       1,
		BuildingSlot: 22,
	}

	_, err := decide(s, cmd)
	if err != ErrInsufficientResources {
		t.Fatalf("expected ErrInsufficientResources, got %v", err)
	}
}

// The stock is settled to the command's tick.
func TestQueueTroops_StockSettlesToTheCommandTick(t *testing.T) {
	evts := villageWithBarracks(support.Roman)
	evts[0].(*events.VillageCreated).ResourceFieldLayout = support.ResourceFieldLayout(3) // 8 wood per hour
	// A Legionnaire costs 120 wood: leave 112, which an hour's growth tops up.
	s := applyEvents(append(evts, &events.ResourcesConsumed{WorldID: testWorldID, VillageID: testVillageID, Amount: support.Resources{638, 0, 0, 0}})...)
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.Legionnaire, Amount: 1, BuildingSlot: 22, CurrentTick: 1800}
	if _, err := decide(s, cmd); err != ErrInsufficientResources {
		t.Fatalf("after half an hour: %v", err)
	}
	cmd.CurrentTick = 3600
	out, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("after an hour: %v", err)
	}
	if consumed := out[1].(*events.ResourcesConsumed); consumed.Tick != 3600 {
		t.Errorf("ResourcesConsumed.Tick = %d, want 3600", consumed.Tick)
	}
}
