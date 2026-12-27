package economy

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func village(t *testing.T, evts ...cqrs.Event) *Village {
	t.Helper()
	v := &Village{}
	for _, e := range evts {
		if !v.Apply(&cqrs.Envelope{Event: e}) {
			t.Fatalf("Apply(%T) not handled", e)
		}
	}
	return v
}

func TestThePlusBonusRaisesTheRate(t *testing.T) {
	v := village(t, &events.VillageCreated{Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3)}) // 8/8/8/12 per hour
	v.Bonus = [4]int{25, 0, 0, 25}
	if got := v.Rate(); got[0] != 10 || got[1] != 8 || got[3] != 15-v.CropConsumption() {
		t.Errorf("rate with the bonus = %v", got)
	}
}

func TestProductionSettlesOverTicks(t *testing.T) {
	v := village(t, &events.VillageCreated{Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3)}) // 8/8/8/12 per hour
	if v.Stock(0) != StartingResources {
		t.Fatalf("stock at 0 = %v", v.Stock(0))
	}
	// Half an hour: 4/4/4/6.
	if got := v.Stock(1800); got != (support.Resources{754, 754, 754, 756}) {
		t.Errorf("stock after half an hour = %v", got)
	}
	// Twelve and a half hours: 100/100/100/150, capped at 800.
	if got := v.Stock(45000); got != (support.Resources{800, 800, 800, 800}) {
		t.Errorf("stock after 12.5 h = %v, want capped", got)
	}
}

func TestEventsSettleBeforeApplying(t *testing.T) {
	v := village(t,
		&events.VillageCreated{Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		// After an hour (+8 wood) 100 wood is spent.
		&events.ResourcesConsumed{Amount: support.Resources{100, 0, 0, 0}, Tick: 3600},
	)
	if v.Balance[0] != 658 || v.Tick != 3600 {
		t.Fatalf("after spending: %d at tick %d", v.Balance[0], v.Tick)
	}
	// A Main Building at level 1 eats 2 crop per hour; the rate changes
	// from its completion tick on: an hour later crop is 750+12 (first hour) +10 (second).
	v.Apply(&cqrs.Envelope{Event: &events.BuildingCompleted{QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, NewLevel: 1, Tick: 3600}})
	if got := v.Stock(7200); got[3] != 772 {
		t.Errorf("crop after two hours = %d, want 772", got[3])
	}
	if v.Rate()[3] != 10 || v.Population() != 2 {
		t.Errorf("rate %v population %d", v.Rate(), v.Population())
	}
}

func TestTroopsEatAndWarehouseStores(t *testing.T) {
	v := village(t,
		&events.VillageCreated{Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingCompleted{QueueID: uuid.New(), BuildingType: support.Warehouse, Slot: 20, NewLevel: 1},
		&events.TroopTrainingCompleted{QueueID: uuid.New(), TroopType: support.Legionnaire, Amount: 5},
		&events.ReinforcementArrived{MovementID: uuid.New(), Troops: support.Troops{support.Phalanx: 10}},
	)
	if v.Capacity() != (support.Resources{1200, 1200, 1200, 800}) {
		t.Errorf("capacity = %v", v.Capacity())
	}
	// 5 Legionnaires and 10 Phalanxes eat 15 crop and the Warehouse houses 1: 12 - 16 = -4 per hour.
	if v.Rate()[3] != -4 {
		t.Errorf("crop rate = %d, want -4", v.Rate()[3])
	}
	// Negative crop drains the granary, floored at 0.
	if got := v.Stock(3600 * 300); got[3] != 0 {
		t.Errorf("crop after 300 h at -4 = %d, want 0", got[3])
	}
	v.Apply(&cqrs.Envelope{Event: &events.TroopsSent{Troops: support.Troops{support.Legionnaire: 5}, MovementType: support.MovementRaid, DepartureTick: 10, ArrivalTick: 20}})
	if v.Troops[support.Legionnaire] != 0 || v.Rate()[3] != 1 {
		t.Errorf("after sending: troops %v rate %v", v.Troops, v.Rate())
	}
}

func TestCanAffordAtATick(t *testing.T) {
	v := village(t, &events.VillageCreated{Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3)})
	cost := support.Resources{760, 0, 0, 0}
	if v.CanAfford(cost, 0) {
		t.Error("affordable at tick 0")
	}
	if !v.CanAfford(cost, 3600*2) {
		t.Error("not affordable after two hours of 8 wood")
	}
}

func TestConquestWipesTheTroopsAndGuestsFall(t *testing.T) {
	movement := uuid.New()
	v := village(t,
		&events.VillageCreated{Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3), Tick: 100},
		&events.TroopTrainingCompleted{QueueID: uuid.New(), TroopType: support.Legionnaire, Amount: 5, Tick: 100},
		&events.ReinforcementArrived{MovementID: movement, Troops: support.Troops{support.Phalanx: 10}, Tick: 100},
	)
	if v.Tick != 100 || v.Stock(100) != StartingResources {
		t.Fatalf("created at tick 100: tick %d, stock %v", v.Tick, v.Stock(100))
	}
	v.Apply(&cqrs.Envelope{Event: &events.BattleResolved{ReinforcementLosses: map[uuid.UUID]support.Troops{movement: {support.Phalanx: 4}}, ResolvedTick: 200}})
	if v.Guests[support.Phalanx] != 6 {
		t.Errorf("guests after the battle = %v", v.Guests)
	}
	v.Apply(&cqrs.Envelope{Event: &events.VillageConquered{Tribe: support.Gual, Tick: 300}})
	if len(v.Troops) != 0 || v.Tribe != support.Gual || v.Guests[support.Phalanx] != 6 {
		t.Errorf("after the conquest: troops %v, tribe %s, guests %v", v.Troops, v.Tribe, v.Guests)
	}
}

// Below an empty granary the village owes crop: settling in steps owes
// the same as at once, crop coming in pays it, and starving settles it.
func TestCropOwedBeyondAnEmptyGranary(t *testing.T) {
	created := &events.VillageCreated{VillageID: uuid.New(), Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3), SpeedMultiplier: 1}
	trained := &events.TroopTrainingCompleted{TroopType: support.Legionnaire, Amount: 200}
	v := village(t, created, trained)
	rate := v.Rate()[3]
	if rate >= 0 || v.Starving(0) {
		t.Fatalf("rate %d", rate)
	}
	once := *v
	once.Settle(36000)
	stepped := *v
	for tick := int64(1000); tick <= 36000; tick += 1000 {
		stepped.Settle(tick)
	}
	if once.Owed <= 0 || once.Owed != stepped.Owed || once.Balance[3] != 0 {
		t.Errorf("owed at once %d, in steps %d, crop %d", once.Owed, stepped.Owed, once.Balance[3])
	}
	if !v.Starving(36000) {
		t.Errorf("not starving")
	}
	v.Apply(&cqrs.Envelope{Event: &events.ResourcesReceived{Amount: support.Resources{0, 0, 0, 100}, Tick: 36000}})
	if v.Owed != once.Owed-100 || v.Balance[3] != 0 {
		t.Errorf("after 100 crop: owed %d, crop %d", v.Owed, v.Balance[3])
	}
	v.Apply(&cqrs.Envelope{Event: &events.TroopsStarved{Own: support.Troops{support.Legionnaire: 200}, Tick: 36000}})
	if v.Owed != 0 || v.Troops[support.Legionnaire] != 0 || v.Starving(72000) {
		t.Errorf("after starving: owed %d, troops %v", v.Owed, v.Troops)
	}
}
