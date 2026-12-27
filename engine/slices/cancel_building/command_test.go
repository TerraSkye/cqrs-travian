package cancel_building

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
	testQueueID   = uuid.MustParse("00000000-0000-0000-0000-000000000005")
)

func villageCreatedEvent() *events.VillageCreated {
	return &events.VillageCreated{
		WorldID:   testWorldID,
		VillageID: testVillageID,
		PlayerID:  testPlayerID,
		Tribe:     support.Gual,
	}
}

func applyEvents(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func TestCancelBuilding_HappyPath_NewConstruction_FullRefund(t *testing.T) {
	// toLevel == 1 (new building) -> 100% refund, wasNewBuilding true
	s := applyEvents(
		villageCreatedEvent(),
		&events.BuildingQueued{
			WorldID:      testWorldID,
			VillageID:    testVillageID,
			QueueID:      testQueueID,
			Slot:         25,
			BuildingType: support.MainBuilding,
			FromLevel:    0,
			ToLevel:      1,
			Cost:         support.Resources{70, 40, 60, 20},
		},
	)

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: testQueueID}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 2 {
		t.Fatalf("expected 2 events, got %d", len(evts))
	}

	cancelled, ok := evts[0].(*events.BuildingCancelled)
	if !ok {
		t.Fatalf("expected BuildingCancelled, got %T", evts[0])
	}
	if !cancelled.WasNewBuilding {
		t.Errorf("expected wasNewBuilding true")
	}
	if cancelled.RefundRate != 1.0 {
		t.Errorf("expected refundRate 1.0, got %v", cancelled.RefundRate)
	}
	if cancelled.RefundedResources != (support.Resources{70, 40, 60, 20}) {
		t.Errorf("expected full refund, got %v", cancelled.RefundedResources)
	}

	received, ok := evts[1].(*events.ResourcesReceived)
	if !ok {
		t.Fatalf("expected ResourcesReceived, got %T", evts[1])
	}
	if received.Amount != (support.Resources{70, 40, 60, 20}) {
		t.Errorf("expected refund amount to match cost, got %v", received.Amount)
	}
}

func TestCancelBuilding_HappyPath_Upgrade_PartialRefund(t *testing.T) {
	// toLevel > 1 (upgrade) -> 75% refund, wasNewBuilding false
	s := applyEvents(
		villageCreatedEvent(),
		&events.BuildingQueued{
			WorldID:      testWorldID,
			VillageID:    testVillageID,
			QueueID:      testQueueID,
			Slot:         1,
			BuildingType: support.Woodcutter,
			FromLevel:    3,
			ToLevel:      4,
			Cost:         support.Resources{100, 100, 100, 100},
		},
	)

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: testQueueID}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	cancelled := evts[0].(*events.BuildingCancelled)
	if cancelled.WasNewBuilding {
		t.Errorf("expected wasNewBuilding false")
	}
	if cancelled.RefundRate != 0.75 {
		t.Errorf("expected refundRate 0.75, got %v", cancelled.RefundRate)
	}
	if cancelled.RefundedResources != (support.Resources{75, 75, 75, 75}) {
		t.Errorf("expected 75%% refund, got %v", cancelled.RefundedResources)
	}
}

func TestCancelBuilding_Guard_VillageNotFound(t *testing.T) {
	s := initialState()
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: testQueueID}
	_, err := decide(s, cmd)
	if err != ErrVillageNotFound {
		t.Fatalf("expected ErrVillageNotFound, got %v", err)
	}
}

func TestCancelBuilding_Guard_NotVillageOwner(t *testing.T) {
	s := applyEvents(
		villageCreatedEvent(),
		&events.BuildingQueued{VillageID: testVillageID, QueueID: testQueueID, ToLevel: 1},
	)
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: otherPlayerID, QueueID: testQueueID}
	_, err := decide(s, cmd)
	if err != ErrNotVillageOwner {
		t.Fatalf("expected ErrNotVillageOwner, got %v", err)
	}
}

func TestCancelBuilding_Guard_QueueItemNotFound(t *testing.T) {
	s := applyEvents(villageCreatedEvent())
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: testQueueID}
	_, err := decide(s, cmd)
	if err != ErrQueueItemNotFound {
		t.Fatalf("expected ErrQueueItemNotFound, got %v", err)
	}
}

func TestCancelBuilding_Guard_AlreadyCompleted(t *testing.T) {
	s := applyEvents(
		villageCreatedEvent(),
		&events.BuildingQueued{VillageID: testVillageID, QueueID: testQueueID, ToLevel: 1},
		&events.BuildingCompleted{VillageID: testVillageID, QueueID: testQueueID, NewLevel: 1},
	)
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: testQueueID}
	_, err := decide(s, cmd)
	if err != ErrQueueItemNotFound {
		t.Fatalf("expected ErrQueueItemNotFound for already-completed item, got %v", err)
	}
}

func TestCancelBuilding_Guard_AlreadyCancelled(t *testing.T) {
	s := applyEvents(
		villageCreatedEvent(),
		&events.BuildingQueued{VillageID: testVillageID, QueueID: testQueueID, ToLevel: 1},
		&events.BuildingCancelled{VillageID: testVillageID, QueueID: testQueueID},
	)
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: testQueueID}
	_, err := decide(s, cmd)
	if err != ErrQueueItemNotFound {
		t.Fatalf("expected ErrQueueItemNotFound for already-cancelled item, got %v", err)
	}
}

// Cancelling the job ahead moves the waiting job up: it starts now; on
// another slot with its own levels and time, on the same slot one level
// lower in the cancelled job's time, the building kept.
func TestCancelBuilding_MovesTheWaitingJobUp(t *testing.T) {
	ahead, waiting := uuid.New(), uuid.New()
	queue := func(waitingSlot, from int) state {
		return applyEvents(
			villageCreatedEvent(),
			&events.BuildingQueued{WorldID: testWorldID, VillageID: testVillageID, QueueID: ahead, Slot: 20, BuildingType: support.Warehouse, FromLevel: 0, ToLevel: 1, DurationTicks: 40, Cost: support.Resources{100, 100, 100, 100}},
			&events.BuildingQueued{WorldID: testWorldID, VillageID: testVillageID, QueueID: waiting, Slot: waitingSlot, BuildingType: support.Warehouse, FromLevel: from, ToLevel: from + 1, DurationTicks: 70, StartTick: 40, WaitsFor: ahead},
		)
	}
	cancel := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: ahead, CurrentTick: 15}

	evts, err := decide(queue(21, 0), cancel)
	if err != nil || len(evts) != 3 {
		t.Fatalf("other slot: %v, %v", evts, err)
	}
	if !evts[0].(*events.BuildingCancelled).WasNewBuilding {
		t.Error("other slot: the cancelled new building should clear its slot")
	}
	if r := evts[2].(*events.BuildingRescheduled); r.QueueID != waiting || r.StartTick != 15 || r.ToLevel != 1 || r.DurationTicks != 70 {
		t.Errorf("other slot: %+v", r)
	}

	evts, err = decide(queue(20, 1), cancel)
	if err != nil || len(evts) != 3 {
		t.Fatalf("same slot: %v, %v", evts, err)
	}
	if evts[0].(*events.BuildingCancelled).WasNewBuilding {
		t.Error("same slot: the building must stay for the waiting job")
	}
	if r := evts[2].(*events.BuildingRescheduled); r.FromLevel != 0 || r.ToLevel != 1 || r.DurationTicks != 40 || r.StartTick != 15 {
		t.Errorf("same slot: %+v", r)
	}

	// Cancelling the waiting job itself touches nothing else.
	cancel.QueueID = waiting
	if evts, err := decide(queue(21, 0), cancel); err != nil || len(evts) != 2 {
		t.Errorf("the waiting job: %v, %v", evts, err)
	}
}
