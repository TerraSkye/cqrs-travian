package destroy_building

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	testWorldID    = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	testVillageID  = uuid.MustParse("00000000-0000-0000-0000-000000000002")
	testAttackerID = uuid.MustParse("00000000-0000-0000-0000-000000000003")
)

func applyEvents(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func TestDestroyBuilding_HappyPath_PartialDestruction(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID},
		&events.BuildingCompleted{VillageID: testVillageID, Slot: 25, BuildingType: support.Warehouse, NewLevel: 10},
	)

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, AttackerID: testAttackerID, Slot: 25, LevelsDestroyed: 3, CatapultsUsed: 20}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evts))
	}
	destroyed, ok := evts[0].(*events.BuildingDestroyed)
	if !ok {
		t.Fatalf("expected BuildingDestroyed, got %T", evts[0])
	}
	if destroyed.FromLevel != 10 || destroyed.ToLevel != 7 {
		t.Errorf("expected 10->7, got %d->%d", destroyed.FromLevel, destroyed.ToLevel)
	}
	if destroyed.AttackerID != testAttackerID {
		t.Errorf("expected attacker recorded")
	}
}

func TestDestroyBuilding_HappyPath_ClampsAtZero(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID},
		&events.BuildingCompleted{VillageID: testVillageID, Slot: 25, BuildingType: support.Warehouse, NewLevel: 2},
	)

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, AttackerID: testAttackerID, Slot: 25, LevelsDestroyed: 10}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	destroyed := evts[0].(*events.BuildingDestroyed)
	if destroyed.ToLevel != 0 {
		t.Errorf("expected level clamped to 0, got %d", destroyed.ToLevel)
	}
}

func TestDestroyBuilding_Idempotent_AlreadyRubble(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID},
		&events.BuildingCompleted{VillageID: testVillageID, Slot: 25, BuildingType: support.Warehouse, NewLevel: 0},
	)

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, AttackerID: testAttackerID, Slot: 25, LevelsDestroyed: 5}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if evts != nil {
		t.Fatalf("expected no-op for already-rubble target, got %v", evts)
	}
}

func TestDestroyBuilding_Guard_VillageNotFound(t *testing.T) {
	s := initialState()
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, AttackerID: testAttackerID, Slot: 25, LevelsDestroyed: 1}
	_, err := decide(s, cmd)
	if err != ErrVillageNotFound {
		t.Fatalf("expected ErrVillageNotFound, got %v", err)
	}
}

func TestDestroyBuilding_DoesNotAffectPendingQueue(t *testing.T) {
	// Verifies the documented rule: catapults never cancel a pending queue item.
	// This slice simply doesn't evolve on BuildingQueued at all, so a queued
	// item has zero influence on the decision — assert destruction still proceeds.
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID},
		&events.BuildingCompleted{VillageID: testVillageID, Slot: 25, BuildingType: support.Academy, NewLevel: 10},
		&events.BuildingQueued{VillageID: testVillageID, Slot: 25, BuildingType: support.Academy, FromLevel: 10, ToLevel: 11},
	)

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, AttackerID: testAttackerID, Slot: 25, LevelsDestroyed: 4}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	destroyed := evts[0].(*events.BuildingDestroyed)
	if destroyed.FromLevel != 10 || destroyed.ToLevel != 6 {
		t.Errorf("expected 10->6 regardless of pending queue item, got %d->%d", destroyed.FromLevel, destroyed.ToLevel)
	}
}
