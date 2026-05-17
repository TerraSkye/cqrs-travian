package queue_building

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

// villageCreatedEvent returns a VillageCreated event for a given tribe.
func villageCreatedEvent(tribe support.Tribe) *events.VillageCreated {
	return &events.VillageCreated{
		WorldID:   testWorldID,
		VillageID: testVillageID,
		PlayerID:  testPlayerID,
		Tribe:     tribe,
	}
}

// applyEvents builds a state by evolving the initial state through given events.
func applyEvents(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func TestQueueBuilding_HappyPath_ResourceField(t *testing.T) {
	s := applyEvents(villageCreatedEvent(support.Gual))
	// Woodcutter (type 1) in slot 1, current level 0 → upgrade to level 1
	// Cost at level 0→1: wood=40, clay=100, iron=50, crop=60 (from buidata.php)
	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         1,
		BuildingType: support.Woodcutter,
	}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 2 {
		t.Fatalf("expected 2 events, got %d", len(evts))
	}

	queued, ok := evts[0].(*events.BuildingQueued)
	if !ok {
		t.Fatalf("expected BuildingQueued, got %T", evts[0])
	}
	if queued.Slot != 1 {
		t.Errorf("expected slot 1, got %d", queued.Slot)
	}
	if queued.FromLevel != 0 || queued.ToLevel != 1 {
		t.Errorf("expected level 0→1, got %d→%d", queued.FromLevel, queued.ToLevel)
	}
	if queued.Cost[0] != 40 {
		t.Errorf("expected wood cost 40, got %d", queued.Cost[0])
	}

	if _, ok := evts[1].(*events.ResourcesConsumed); !ok {
		t.Fatalf("expected ResourcesConsumed, got %T", evts[1])
	}
}

func TestQueueBuilding_HappyPath_RomanDualQueue(t *testing.T) {
	// Romans can have 1 resource field job AND 1 building job simultaneously
	s := applyEvents(
		villageCreatedEvent(support.Roman),
		// Woodcutter slot 1 already in queue
		&events.BuildingQueued{
			WorldID:      testWorldID,
			VillageID:    testVillageID,
			Slot:         1,
			BuildingType: support.Woodcutter,
			FromLevel:    0,
			ToLevel:      1,
		},
	)

	// Now queue a building (slot 25 = MainBuilding)
	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         25,
		BuildingType: support.MainBuilding,
	}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("Roman should allow building queue while resource queue is occupied: %v", err)
	}
	if len(evts) != 2 {
		t.Fatalf("expected 2 events, got %d", len(evts))
	}
}

func TestQueueBuilding_Guard_VillageNotFound(t *testing.T) {
	s := initialState() // no VillageCreated

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         1,
		BuildingType: support.Woodcutter,
	}

	_, err := decide(s, cmd)
	if err != ErrVillageNotFound {
		t.Fatalf("expected ErrVillageNotFound, got %v", err)
	}
}

func TestQueueBuilding_Guard_NotVillageOwner(t *testing.T) {
	s := applyEvents(villageCreatedEvent(support.Gual))

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     otherPlayerID, // wrong player
		Slot:         1,
		BuildingType: support.Woodcutter,
	}

	_, err := decide(s, cmd)
	if err != ErrNotVillageOwner {
		t.Fatalf("expected ErrNotVillageOwner, got %v", err)
	}
}

func TestQueueBuilding_Guard_InvalidSlot(t *testing.T) {
	s := applyEvents(villageCreatedEvent(support.Gual))

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         0, // invalid
		BuildingType: support.Woodcutter,
	}

	_, err := decide(s, cmd)
	if err != ErrInvalidSlot {
		t.Fatalf("expected ErrInvalidSlot, got %v", err)
	}
}

func TestQueueBuilding_Guard_InvalidBuildingType(t *testing.T) {
	s := applyEvents(villageCreatedEvent(support.Gual))

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         1,
		BuildingType: support.BuildingType(999), // unknown type
	}

	_, err := decide(s, cmd)
	if err != ErrInvalidBuildingType {
		t.Fatalf("expected ErrInvalidBuildingType, got %v", err)
	}
}

func TestQueueBuilding_Guard_AlreadyMaxLevel(t *testing.T) {
	// Woodcutter max level is 20; set it to 20 via BuildingCompleted
	s := applyEvents(
		villageCreatedEvent(support.Gual),
		&events.BuildingCompleted{
			WorldID:      testWorldID,
			VillageID:    testVillageID,
			Slot:         1,
			BuildingType: support.Woodcutter,
			NewLevel:     20,
		},
	)

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         1,
		BuildingType: support.Woodcutter,
	}

	_, err := decide(s, cmd)
	if err != ErrAlreadyMaxLevel {
		t.Fatalf("expected ErrAlreadyMaxLevel, got %v", err)
	}
}

func TestQueueBuilding_Guard_QueueFull_NonRoman(t *testing.T) {
	s := applyEvents(
		villageCreatedEvent(support.Gual),
		// One job already in queue
		&events.BuildingQueued{
			WorldID:      testWorldID,
			VillageID:    testVillageID,
			Slot:         1,
			BuildingType: support.Woodcutter,
			FromLevel:    0,
			ToLevel:      1,
		},
	)

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         2, // try to queue another field
		BuildingType: support.ClayPit,
	}

	_, err := decide(s, cmd)
	if err != ErrQueueFull {
		t.Fatalf("expected ErrQueueFull, got %v", err)
	}
}

func TestQueueBuilding_Guard_QueueFull_Roman_ResourceTrack(t *testing.T) {
	s := applyEvents(
		villageCreatedEvent(support.Roman),
		&events.BuildingQueued{
			WorldID:      testWorldID,
			VillageID:    testVillageID,
			Slot:         1,
			BuildingType: support.Woodcutter,
			FromLevel:    0,
			ToLevel:      1,
		},
	)

	// Try to queue another resource field — Roman resource track is full
	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         2,
		BuildingType: support.ClayPit,
	}

	_, err := decide(s, cmd)
	if err != ErrQueueFull {
		t.Fatalf("expected ErrQueueFull for Roman resource track, got %v", err)
	}
}

func TestQueueBuilding_Guard_InsufficientResources(t *testing.T) {
	s := applyEvents(villageCreatedEvent(support.Gual))
	// Drain all resources
	s = evolve(s, &cqrs.Envelope{Event: &events.ResourcesConsumed{
		WorldID:   testWorldID,
		VillageID: testVillageID,
		Amount:    support.Resources{750, 750, 750, 750},
	}})

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         1,
		BuildingType: support.Woodcutter,
	}

	_, err := decide(s, cmd)
	if err != ErrInsufficientResources {
		t.Fatalf("expected ErrInsufficientResources, got %v", err)
	}
}
