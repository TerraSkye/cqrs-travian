package complete_building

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
	testQueueID   = uuid.MustParse("00000000-0000-0000-0000-000000000010")
	otherQueueID  = uuid.MustParse("00000000-0000-0000-0000-000000000011")
)

func applyEvents(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func villageCreatedEvent() *events.VillageCreated {
	return &events.VillageCreated{
		WorldID:   testWorldID,
		VillageID: testVillageID,
		PlayerID:  uuid.New(),
		Tribe:     support.Gual,
	}
}

func buildingQueuedEvent() *events.BuildingQueued {
	return &events.BuildingQueued{
		WorldID:       testWorldID,
		VillageID:     testVillageID,
		QueueID:       testQueueID,
		BuildingType:  support.Woodcutter,
		Slot:          1,
		FromLevel:     0,
		ToLevel:       1,
		DurationTicks: 600, // 600 seconds
	}
}

func TestCompleteBuilding_HappyPath(t *testing.T) {
	s := applyEvents(villageCreatedEvent(), buildingQueuedEvent())
	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		QueueID:      testQueueID,
		BuildingType: support.Woodcutter,
		Slot:         1,
		NewLevel:     1,
	}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evts))
	}
	completed, ok := evts[0].(*events.BuildingCompleted)
	if !ok {
		t.Fatalf("expected BuildingCompleted, got %T", evts[0])
	}
	if completed.QueueID != testQueueID {
		t.Errorf("expected QueueID %v, got %v", testQueueID, completed.QueueID)
	}
	if completed.Slot != 1 {
		t.Errorf("expected Slot 1, got %d", completed.Slot)
	}
	if completed.NewLevel != 1 {
		t.Errorf("expected NewLevel 1, got %d", completed.NewLevel)
	}
}

func TestCompleteBuilding_Idempotent_AlreadyCompleted(t *testing.T) {
	s := applyEvents(
		villageCreatedEvent(),
		buildingQueuedEvent(),
		// BuildingCompleted moves QueueID from pending to completed
		&events.BuildingCompleted{
			WorldID:      testWorldID,
			VillageID:    testVillageID,
			QueueID:      testQueueID,
			BuildingType: support.Woodcutter,
			Slot:         1,
			NewLevel:     1,
		},
	)
	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		QueueID:      testQueueID,
		BuildingType: support.Woodcutter,
		Slot:         1,
		NewLevel:     1,
	}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected nil error for idempotent call, got %v", err)
	}
	if evts != nil {
		t.Fatalf("expected nil events for idempotent call, got %v", evts)
	}
}

func TestCompleteBuilding_Guard_VillageNotFound(t *testing.T) {
	s := initialState() // no VillageCreated
	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		QueueID:      testQueueID,
		BuildingType: support.Woodcutter,
		Slot:         1,
		NewLevel:     1,
	}

	_, err := decide(s, cmd)
	if err != ErrVillageNotFound {
		t.Fatalf("expected ErrVillageNotFound, got %v", err)
	}
}

func TestCompleteBuilding_Guard_BuildingNotQueued(t *testing.T) {
	s := applyEvents(villageCreatedEvent())
	// No BuildingQueued event — QueueID not in pending
	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		QueueID:      testQueueID,
		BuildingType: support.Woodcutter,
		Slot:         1,
		NewLevel:     1,
	}

	_, err := decide(s, cmd)
	if err != ErrBuildingNotQueued {
		t.Fatalf("expected ErrBuildingNotQueued, got %v", err)
	}
}

func TestCompleteBuilding_Guard_WrongQueueID(t *testing.T) {
	s := applyEvents(villageCreatedEvent(), buildingQueuedEvent())
	// Using a different QueueID than the one queued
	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		QueueID:      otherQueueID, // not in pending
		BuildingType: support.Woodcutter,
		Slot:         1,
		NewLevel:     1,
	}

	_, err := decide(s, cmd)
	if err != ErrBuildingNotQueued {
		t.Fatalf("expected ErrBuildingNotQueued, got %v", err)
	}
}

func TestCompleteBuilding_Guard_CancelledBuilding(t *testing.T) {
	s := applyEvents(
		villageCreatedEvent(),
		buildingQueuedEvent(),
		&events.BuildingCancelled{
			WorldID:   testWorldID,
			VillageID: testVillageID,
			QueueID:   testQueueID,
		},
	)
	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		QueueID:      testQueueID,
		BuildingType: support.Woodcutter,
		Slot:         1,
		NewLevel:     1,
	}

	_, err := decide(s, cmd)
	if err != ErrBuildingNotQueued {
		t.Fatalf("expected ErrBuildingNotQueued for cancelled building, got %v", err)
	}
}

func TestCeilDiv(t *testing.T) {
	tests := []struct {
		a, b, want int64
	}{
		{0, 3600, 0},
		{-1, 3600, 0},
		{3600, 3600, 1},
		{3601, 3600, 2},
		{600, 3600, 1},   // 10-minute build → 1 tick
		{7200, 3600, 2},  // 2-hour build → 2 ticks
		{7201, 3600, 3},  // just over 2 hours → 3 ticks
	}
	for _, tt := range tests {
		got := ceilDiv(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("ceilDiv(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}
