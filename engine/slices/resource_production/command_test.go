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
	return &events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID}
}

func produce(t *testing.T, s state, rate support.Resources, from, to int64) *events.ResourcesProduced {
	t.Helper()
	evts, err := decide(s, Command{WorldID: testWorldID, VillageID: testVillageID, Rate: rate, FromTick: from, ToTick: to})
	if err != nil {
		t.Fatalf("decide: %v", err)
	}
	if len(evts) == 0 {
		return nil
	}
	return evts[0].(*events.ResourcesProduced)
}

func TestProduceResources_WholeUnitsPerHour(t *testing.T) {
	s := applyEvents(villageCreatedEvent())
	// 3600 per hour is one per second-tick.
	got := produce(t, s, support.Resources{3600, 7200, 0, 3600}, 0, 10)
	if got.Amount != (support.Resources{10, 20, 0, 10}) || got.Carry != (support.Resources{}) || got.TickCount != 10 {
		t.Fatalf("got %+v", got)
	}
}

func TestProduceResources_CarriesFractions(t *testing.T) {
	s := applyEvents(villageCreatedEvent())
	// 2 per hour over 1000 seconds is 0.55 of a unit: nothing paid, all carried.
	first := produce(t, s, support.Resources{2, 0, 0, 0}, 0, 1000)
	if first.Amount != (support.Resources{}) || first.Carry != (support.Resources{2000, 0, 0, 0}) {
		t.Fatalf("first = %+v", first)
	}
	// Another 1000 seconds: 4000 resource-seconds pays one unit, carries 400.
	s = applyEvents(villageCreatedEvent(), first)
	second := produce(t, s, support.Resources{2, 0, 0, 0}, 1000, 2000)
	if second.Amount != (support.Resources{1, 0, 0, 0}) || second.Carry != (support.Resources{400, 0, 0, 0}) {
		t.Fatalf("second = %+v", second)
	}
}

func TestProduceResources_NegativeCropRoundsDown(t *testing.T) {
	s := applyEvents(villageCreatedEvent())
	got := produce(t, s, support.Resources{0, 0, 0, -2}, 0, 1000)
	if got.Amount != (support.Resources{0, 0, 0, -1}) || got.Carry != (support.Resources{0, 0, 0, 1600}) {
		t.Fatalf("got %+v", got)
	}
}

func TestProduceResources_Idempotent(t *testing.T) {
	s := applyEvents(villageCreatedEvent(), &events.ResourcesProduced{WorldID: testWorldID, VillageID: testVillageID, Amount: support.Resources{1, 1, 1, 1}, TickCount: 100})
	if got := produce(t, s, support.Resources{3600, 3600, 3600, 3600}, 0, 100); got != nil {
		t.Fatalf("produced again for tick 100: %+v", got)
	}
	// A command that overlaps what was produced only pays the new ticks.
	if got := produce(t, s, support.Resources{3600, 3600, 3600, 3600}, 50, 110); got.Amount != (support.Resources{10, 10, 10, 10}) {
		t.Fatalf("overlapping command paid %+v", got.Amount)
	}
}

func TestProduceResources_NothingToPayIsNoEvent(t *testing.T) {
	s := applyEvents(villageCreatedEvent())
	if got := produce(t, s, support.Resources{}, 0, 100); got != nil {
		t.Fatalf("a village without production recorded %+v", got)
	}
}

func TestProduceResources_Guard_VillageNotFound(t *testing.T) {
	if _, err := decide(initialState(), Command{WorldID: testWorldID, VillageID: testVillageID, Rate: support.Resources{5, 5, 5, 10}, ToTick: 1}); err != ErrVillageNotFound {
		t.Fatalf("expected ErrVillageNotFound, got %v", err)
	}
}
