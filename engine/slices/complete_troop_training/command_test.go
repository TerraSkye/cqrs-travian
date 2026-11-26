package complete_troop_training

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
	testQueueID   = uuid.MustParse("00000000-0000-0000-0000-000000000003")
)

func applyEvents(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func TestCompleteTroopTraining_HappyPath(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID},
		&events.TroopTrainingQueued{VillageID: testVillageID, QueueID: testQueueID, TroopType: support.TroopType(1), Amount: 5},
	)

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, QueueID: testQueueID, TroopType: support.TroopType(1), Amount: 5}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evts))
	}
	completed, ok := evts[0].(*events.TroopTrainingCompleted)
	if !ok {
		t.Fatalf("expected TroopTrainingCompleted, got %T", evts[0])
	}
	if completed.Amount != 5 {
		t.Errorf("expected amount 5, got %d", completed.Amount)
	}
}

func TestCompleteTroopTraining_Idempotent(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID},
		&events.TroopTrainingQueued{VillageID: testVillageID, QueueID: testQueueID, TroopType: support.TroopType(1), Amount: 5},
		&events.TroopTrainingCompleted{VillageID: testVillageID, QueueID: testQueueID, TroopType: support.TroopType(1), Amount: 5},
	)

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, QueueID: testQueueID, TroopType: support.TroopType(1), Amount: 5}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error (idempotent no-op), got %v", err)
	}
	if evts != nil {
		t.Fatalf("expected no events, got %v", evts)
	}
}

func TestCompleteTroopTraining_Guard_VillageNotFound(t *testing.T) {
	s := initialState()
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, QueueID: testQueueID}
	_, err := decide(s, cmd)
	if err != ErrVillageNotFound {
		t.Fatalf("expected ErrVillageNotFound, got %v", err)
	}
}

func TestCompleteTroopTraining_Guard_NotInQueue(t *testing.T) {
	s := applyEvents(&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID})
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, QueueID: testQueueID}
	_, err := decide(s, cmd)
	if err != ErrNotInQueue {
		t.Fatalf("expected ErrNotInQueue, got %v", err)
	}
}

func TestCompleteTroopTraining_UnitByUnit(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID},
		&events.TroopTrainingQueued{VillageID: testVillageID, QueueID: testQueueID, TroopType: support.TroopType(1), Amount: 3},
	)
	first, err := decide(s, Command{WorldID: testWorldID, VillageID: testVillageID, QueueID: testQueueID, TroopType: support.TroopType(1), Amount: 1})
	if err != nil || first[0].(*events.TroopTrainingCompleted).Amount != 1 {
		t.Fatalf("first unit: %v, %v", first, err)
	}
	s = evolve(s, &cqrs.Envelope{Event: first[0]})
	// Asking for more than remain pays out the rest only.
	rest, err := decide(s, Command{WorldID: testWorldID, VillageID: testVillageID, QueueID: testQueueID, TroopType: support.TroopType(1), Amount: 5})
	if err != nil || rest[0].(*events.TroopTrainingCompleted).Amount != 2 {
		t.Fatalf("rest: %v, %v", rest, err)
	}
	s = evolve(s, &cqrs.Envelope{Event: rest[0]})
	if again, err := decide(s, Command{WorldID: testWorldID, VillageID: testVillageID, QueueID: testQueueID, TroopType: support.TroopType(1), Amount: 1}); err != nil || again != nil {
		t.Fatalf("after the batch is done: %v, %v", again, err)
	}
}
