package resource_production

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
	}
}

func TestProduceResources_HappyPath(t *testing.T) {
	s := applyEvents(villageCreatedEvent())

	amount := support.Resources{20, 20, 20, 30}
	cmd := Command{
		WorldID:   testWorldID,
		VillageID: testVillageID,
		Amount:    amount,
		TickCount: 1,
	}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evts))
	}

	produced, ok := evts[0].(*events.ResourcesProduced)
	if !ok {
		t.Fatalf("expected ResourcesProduced, got %T", evts[0])
	}
	if produced.Amount != amount {
		t.Errorf("expected amount %v, got %v", amount, produced.Amount)
	}
	if produced.TickCount != 1 {
		t.Errorf("expected tick 1, got %d", produced.TickCount)
	}
}

func TestProduceResources_Guard_VillageNotFound(t *testing.T) {
	s := initialState()

	cmd := Command{
		WorldID:   testWorldID,
		VillageID: testVillageID,
		Amount:    support.Resources{5, 5, 5, 10},
		TickCount: 1,
	}

	_, err := decide(s, cmd)
	if err != ErrVillageNotFound {
		t.Fatalf("expected ErrVillageNotFound, got %v", err)
	}
}

func TestProduceResources_Idempotent_SameTick(t *testing.T) {
	s := applyEvents(
		villageCreatedEvent(),
		&events.ResourcesProduced{
			WorldID:   testWorldID,
			VillageID: testVillageID,
			Amount:    support.Resources{20, 20, 20, 30},
			TickCount: 5,
		},
	)

	// Attempt to produce again for tick 5 (already produced)
	cmd := Command{
		WorldID:   testWorldID,
		VillageID: testVillageID,
		Amount:    support.Resources{20, 20, 20, 30},
		TickCount: 5,
	}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error for idempotent call, got %v", err)
	}
	if len(evts) != 0 {
		t.Fatalf("expected 0 events for idempotent call, got %d", len(evts))
	}
}

func TestProduceResources_Idempotent_EarlierTick(t *testing.T) {
	s := applyEvents(
		villageCreatedEvent(),
		&events.ResourcesProduced{
			WorldID:   testWorldID,
			VillageID: testVillageID,
			Amount:    support.Resources{20, 20, 20, 30},
			TickCount: 10,
		},
	)

	// Attempt to produce for tick 7 which is before tick 10
	cmd := Command{
		WorldID:   testWorldID,
		VillageID: testVillageID,
		Amount:    support.Resources{20, 20, 20, 30},
		TickCount: 7,
	}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 0 {
		t.Fatalf("expected 0 events for earlier tick, got %d", len(evts))
	}
}

func TestProduceResources_ZeroAmount_Skipped(t *testing.T) {
	s := applyEvents(villageCreatedEvent())

	cmd := Command{
		WorldID:   testWorldID,
		VillageID: testVillageID,
		Amount:    support.Resources{0, 0, 0, 0},
		TickCount: 1,
	}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 0 {
		t.Fatalf("expected 0 events for zero production, got %d", len(evts))
	}
}
