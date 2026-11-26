package village_overview

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func apply(t *testing.T, evs ...cqrs.Event) {
	t.Helper()
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	for _, event := range evs {
		if err := handler.Handle(t.Context(), event); err != nil {
			t.Fatalf("Handle(%T): %v", event, err)
		}
	}
}

func TestVillageStartsWithLayoutAndStartingResources(t *testing.T) {
	world, village := uuid.New(), uuid.New()
	apply(t, &events.VillageCreated{
		WorldID: world, VillageID: village, Name: "Rome", IsCapital: true,
		ResourceFieldLayout: support.ResourceFieldLayout(3),
	})

	rm, err := HandleQuery(t.Context(), Query{VillageID: village})
	if err != nil {
		t.Fatal(err)
	}
	v := rm.Data
	if v.Resources != (support.Resources{750, 750, 750, 750}) {
		t.Errorf("Resources = %v, want 750 each", v.Resources)
	}
	if v.Capacity() != (support.Resources{800, 800, 800, 800}) {
		t.Errorf("Capacity = %v, want 800 each", v.Capacity())
	}
	if v.Slots[1].Type != support.Woodcutter || v.Slots[1].Level != 0 {
		t.Errorf("Slot 1 = %+v, want a level 0 Woodcutter", v.Slots[1])
	}
	// Layout 3 is 4-4-4-6: every field at level 0 produces 2 per hour.
	if v.Production() != (support.Resources{8, 8, 8, 12}) {
		t.Errorf("Production = %v, want 8/8/8/12", v.Production())
	}
	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: village, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Brickyard, Slot: 20, NewLevel: 4},
	)
	if got := villages[village].FieldProduction(); got[1] != 10 { // 8 clay + 20%
		t.Errorf("clay with a level 4 Brickyard = %d, want 10", got[1])
	}
}

func TestBuildingQueueAndCompletion(t *testing.T) {
	world, village, queue := uuid.New(), uuid.New(), uuid.New()
	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: village, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.Tick{WorldID: world, TickCount: 10},
		&events.BuildingQueued{WorldID: world, VillageID: village, QueueID: queue, BuildingType: support.Warehouse, Slot: 20, ToLevel: 1, DurationTicks: 1},
		&events.ResourcesConsumed{WorldID: world, VillageID: village, Amount: support.Resources{130, 160, 90, 40}},
	)
	v := villages[village]
	if !v.Slots[20].Upgrading || v.Slots[20].Type != support.Warehouse || len(v.Queue) != 1 || v.Queue[0].EndTick != 11 {
		t.Fatalf("after queueing: slot = %+v, queue = %+v", v.Slots[20], v.Queue)
	}
	if v.Resources != (support.Resources{620, 590, 660, 710}) {
		t.Errorf("Resources = %v after paying", v.Resources)
	}

	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: village, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingQueued{WorldID: world, VillageID: village, QueueID: queue, BuildingType: support.Warehouse, Slot: 20, ToLevel: 1, DurationTicks: 2000},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: queue, BuildingType: support.Warehouse, Slot: 20, NewLevel: 1},
		&events.ResourcesProduced{WorldID: world, VillageID: village, Amount: support.Resources{1000, 1000, 1000, 1000}, TickCount: 1},
	)
	v = villages[village]
	if v.Slots[20] != (Slot{Type: support.Warehouse, Level: 1}) || len(v.Queue) != 0 {
		t.Fatalf("after completion: slot = %+v, queue = %+v", v.Slots[20], v.Queue)
	}
	if got, want := v.Capacity(), (support.Resources{1200, 1200, 1200, 800}); got != want {
		t.Errorf("Capacity = %v, want %v", got, want)
	}
	// Production is capped at capacity: 1750 wood does not fit in 1200, 1750 crop not in 800.
	if got, want := v.Resources, (support.Resources{1200, 1200, 1200, 800}); got != want {
		t.Errorf("Resources = %v, want %v (capped)", got, want)
	}
	if v.Population() != 1 {
		t.Errorf("Population = %d, want 1", v.Population())
	}
	// The population eats: one of the 12 crop per hour.
	if got := v.Production()[3]; got != 11 {
		t.Errorf("net crop production = %d, want 11", got)
	}
}

func TestCancelledNewBuildingClearsSlotAndDemolitionLowersLevel(t *testing.T) {
	world, village, queue := uuid.New(), uuid.New(), uuid.New()
	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: village, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingQueued{WorldID: world, VillageID: village, QueueID: queue, BuildingType: support.Cranny, Slot: 21, ToLevel: 1},
		&events.BuildingCancelled{WorldID: world, VillageID: village, QueueID: queue, BuildingType: support.Cranny, Slot: 21, ToLevel: 1, WasNewBuilding: true},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, NewLevel: 3},
		&events.BuildingDemolished{WorldID: world, VillageID: village, BuildingType: support.MainBuilding, Slot: 26, FromLevel: 3, ToLevel: 2},
		&events.BuildingDestroyed{WorldID: world, VillageID: village, BuildingType: support.Woodcutter, Slot: 1, FromLevel: 0, ToLevel: 0},
	)
	v := villages[village]
	if v.Slots[21] != (Slot{}) {
		t.Errorf("cancelled new building left slot 21 = %+v", v.Slots[21])
	}
	if v.Slots[26] != (Slot{Type: support.MainBuilding, Level: 2}) {
		t.Errorf("slot 26 = %+v, want Main Building level 2", v.Slots[26])
	}
	if v.Slots[1].Type != support.Woodcutter {
		t.Errorf("a resource field at level 0 must keep its type, got %+v", v.Slots[1])
	}
}

func TestWorldEndedForgetsItsVillages(t *testing.T) {
	ended, running := uuid.New(), uuid.New()
	a, b := uuid.New(), uuid.New()
	apply(t,
		&events.VillageCreated{WorldID: ended, VillageID: a},
		&events.VillageCreated{WorldID: running, VillageID: b},
		&events.WorldEnded{WorldID: ended},
	)
	if _, ok := villages[a]; ok {
		t.Error("village of the ended world is still known")
	}
	if _, ok := villages[b]; !ok {
		t.Error("village of the running world was forgotten")
	}
}

func TestBuildOptionsOnAnEmptySite(t *testing.T) {
	world, village := uuid.New(), uuid.New()
	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: village, Tribe: support.Roman, IsCapital: true, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, NewLevel: 3},
	)
	v := villages[village]

	available, soon := v.BuildOptions(20)
	names := func(opts []BuildOption) map[support.BuildingType]bool {
		m := map[support.BuildingType]bool{}
		for _, o := range opts {
			m[o.Type] = true
		}
		return m
	}
	a, s := names(available), names(soon)
	if !a[support.Cranny] || !a[support.Warehouse] || !a[support.Embassy] || a[support.MainBuilding] || a[support.RallyPoint] {
		t.Errorf("available = %v", a)
	}
	if !s[support.Barracks] || s[support.Brewery] || s[support.GreatWarehouse] || s[support.MainBuilding] {
		t.Errorf("soon = %v", s)
	}
	if rally, _ := v.BuildOptions(39); len(rally) != 1 || rally[0].Type != support.RallyPoint {
		t.Errorf("slot 39 options = %+v, want only the Rally Point", rally)
	}
	if occupied, _ := v.BuildOptions(26); occupied != nil {
		t.Errorf("an occupied slot has options: %+v", occupied)
	}
}

func TestDemolitionInProgress(t *testing.T) {
	world, village, demolition := uuid.New(), uuid.New(), uuid.New()
	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: village, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, NewLevel: 10},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Cranny, Slot: 20, NewLevel: 2},
		&events.Tick{WorldID: world, TickCount: 100},
		&events.BuildingDemolitionQueued{WorldID: world, VillageID: village, DemolitionID: demolition, Slot: 20, BuildingType: support.Cranny, FromLevel: 2, ToLevel: 1, DurationTicks: 30},
	)
	v := villages[village]
	if v.Demolition == nil || v.Demolition.Slot != 20 || v.Demolition.EndTick != 130 {
		t.Fatalf("Demolition = %+v", v.Demolition)
	}
	if got := v.Demolishable(); len(got) != 2 || got[0] != 20 || got[1] != 26 {
		t.Errorf("Demolishable = %v, want [20 26]", got)
	}
	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: village, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Cranny, Slot: 20, NewLevel: 2},
		&events.BuildingDemolitionQueued{WorldID: world, VillageID: village, DemolitionID: demolition, Slot: 20, BuildingType: support.Cranny, FromLevel: 2, ToLevel: 1, DurationTicks: 30},
		&events.BuildingDemolished{WorldID: world, VillageID: village, DemolitionID: demolition, BuildingType: support.Cranny, Slot: 20, FromLevel: 2, ToLevel: 1},
	)
	v = villages[village]
	if v.Demolition != nil || v.Slots[20].Level != 1 {
		t.Errorf("after demolition: job %+v, slot %+v", v.Demolition, v.Slots[20])
	}
}

func TestTrainingAtTheBarracks(t *testing.T) {
	world, village, batch := uuid.New(), uuid.New(), uuid.New()
	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: village, Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Barracks, Slot: 20, NewLevel: 1},
		&events.ResearchCompleted{WorldID: world, VillageID: village, TroopType: support.Praetorian},
		&events.Tick{WorldID: world, TickCount: 50},
		&events.TroopTrainingQueued{WorldID: world, VillageID: village, QueueID: batch, TroopType: support.Legionnaire, Amount: 2, DurationTicks: 1600, BuildingSlot: 20},
	)
	v := villages[village]
	options := v.TrainOptions(20)
	if len(options) != 2 || options[0].Type != support.Legionnaire || options[1].Type != support.Praetorian {
		t.Fatalf("TrainOptions = %+v, want Legionnaire and the researched Praetorian", options)
	}
	// 750 of each: a Legionnaire costs 120/100/150/30, so iron allows 5.
	if options[0].Max != 5 || options[0].Upkeep != 1 || options[0].SecondsPerUnit != 1600 {
		t.Errorf("Legionnaire option = %+v", options[0])
	}
	if got := v.TrainingAt(20); len(got) != 1 || got[0].EndTick != 50+3200 {
		t.Errorf("TrainingAt = %+v", got)
	}
	if v.TrainOptions(26) != nil {
		t.Errorf("the Main Building trains nothing, got %+v", v.TrainOptions(26))
	}

	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: village, Tribe: support.Roman},
		&events.TroopTrainingQueued{WorldID: world, VillageID: village, QueueID: batch, TroopType: support.Legionnaire, Amount: 2, DurationTicks: 1600, BuildingSlot: 20},
		&events.TroopTrainingCompleted{WorldID: world, VillageID: village, QueueID: batch, TroopType: support.Legionnaire, Amount: 2},
	)
	v = villages[village]
	if v.Troops[support.Legionnaire] != 2 || len(v.Training) != 0 {
		t.Errorf("after training: troops %v, training %+v", v.Troops, v.Training)
	}

	// Units finish one by one: a partial completion leaves the rest.
	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: village, Tribe: support.Roman},
		&events.TroopTrainingQueued{WorldID: world, VillageID: village, QueueID: batch, TroopType: support.Legionnaire, Amount: 2, DurationTicks: 1600, BuildingSlot: 20},
		&events.TroopTrainingQueued{WorldID: world, VillageID: village, QueueID: uuid.New(), TroopType: support.Praetorian, Amount: 1, DurationTicks: 1700, BuildingSlot: 20},
		&events.TroopTrainingCompleted{WorldID: world, VillageID: village, QueueID: batch, TroopType: support.Legionnaire, Amount: 1},
	)
	v = villages[village]
	if v.Troops[support.Legionnaire] != 1 || len(v.Training) != 2 || v.Training[0].Amount != 1 || v.Training[0].NextTick != 3200 {
		t.Errorf("after one unit: troops %v, training %+v", v.Troops, v.Training)
	}
	// The second batch waits for the first: it starts at 3200 and ends at 4900.
	if v.Training[1].EndTick != 4900 {
		t.Errorf("second batch EndTick = %d, want 4900", v.Training[1].EndTick)
	}
}

func TestResearchAndSmithyOptions(t *testing.T) {
	world, village := uuid.New(), uuid.New()
	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: village, Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Academy, Slot: 20, NewLevel: 1},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Blacksmith, Slot: 21, NewLevel: 2},
		&events.ResourcesReceived{WorldID: world, VillageID: village, Amount: support.Resources{50000, 50000, 50000, 50000}},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Warehouse, Slot: 22, NewLevel: 20},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Granary, Slot: 23, NewLevel: 20},
		&events.ResourcesReceived{WorldID: world, VillageID: village, Amount: support.Resources{50000, 50000, 50000, 50000}},
		&events.ResearchCompleted{WorldID: world, VillageID: village, TroopType: support.Praetorian},
		&events.TroopUpgradeCompleted{WorldID: world, VillageID: village, TroopType: support.Legionnaire, UpgradeType: support.WeaponUpgrade, NewLevel: 2},
	)
	v := villages[village]

	research := v.ResearchOptions()
	if len(research) == 0 || research[0].Type != support.Imperian {
		t.Fatalf("ResearchOptions = %+v, want Imperian first (Praetorian is researched, Legionnaire needs none)", research)
	}
	for _, o := range research {
		if o.Type == support.Imperian && o.Reason == "" {
			t.Errorf("Imperian needs Academy 5 and Main Building 5, got no reason")
		}
	}

	weapons := v.SmithyOptions(support.WeaponUpgrade)
	byType := map[support.TroopType]SmithyOption{}
	for _, o := range weapons {
		byType[o.Type] = o
	}
	if o := byType[support.Legionnaire]; o.Level != 2 || o.Reason != "Upgrade the Blacksmith first" {
		t.Errorf("Legionnaire at level 2 with a level 2 smithy = %+v", o)
	}
	if o, ok := byType[support.Praetorian]; !ok || o.Reason != "" {
		t.Errorf("Praetorian should be upgradable, got %+v (found %v)", o, ok)
	}
	if _, ok := byType[support.Imperian]; ok {
		t.Error("an unresearched unit is offered at the smithy")
	}
	if v.SmithyOptions(support.ArmorUpgrade) != nil {
		t.Error("without an Armoury there are armour options")
	}
}

func TestExpansionFromTheResidence(t *testing.T) {
	world, village, target := uuid.New(), uuid.New(), uuid.New()
	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: village, Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Residence, Slot: 25, NewLevel: 10},
		&events.TroopTrainingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), TroopType: support.RomanSettler, Amount: 3},
	)
	v := villages[village]
	if reason, ok := v.CanFound(500, 1); !ok || v.ExpansionSlots() != 1 || v.SettlersAtHome() != 3 {
		t.Fatalf("CanFound = %q, %v; slots %d, settlers %d", reason, ok, v.ExpansionSlots(), v.SettlersAtHome())
	}
	if reason, ok := v.CanFound(499, 1); ok || reason != "Not enough culture points." {
		t.Errorf("CanFound with 499 points = %q, %v", reason, ok)
	}
	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: village, Tribe: support.Roman},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Residence, Slot: 25, NewLevel: 10},
		&events.TroopTrainingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), TroopType: support.RomanSettler, Amount: 3},
		&events.TroopsSent{WorldID: world, FromVillageID: village, ToVillageID: target, ToX: 5, ToY: 5, Troops: support.Troops{support.RomanSettler: 3}, MovementType: support.MovementSettle, ArrivalTick: 900},
	)
	v = villages[village]
	if _, ok := v.CanFound(500, 1); ok || v.SettlersAtHome() != 0 || v.ExpansionsUsed != 1 || len(v.Settlers) != 1 {
		t.Errorf("after sending: settlers %d, used %d, parties %+v", v.SettlersAtHome(), v.ExpansionsUsed, v.Settlers)
	}
	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: village, Tribe: support.Roman},
		&events.TroopsSent{WorldID: world, FromVillageID: village, ToVillageID: target, Troops: support.Troops{support.RomanSettler: 3}, MovementType: support.MovementSettle},
		&events.VillageFounded{WorldID: world, VillageID: target, SourceVillage: village},
	)
	if v = villages[village]; len(v.Settlers) != 0 {
		t.Errorf("party still listed after founding: %+v", v.Settlers)
	}
}

func TestMerchantsFromAndToTheVillage(t *testing.T) {
	world, a, b, trade := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: a, Tribe: support.Teutons},
		&events.VillageCreated{WorldID: world, VillageID: b, Tribe: support.Roman},
		&events.BuildingCompleted{WorldID: world, VillageID: a, QueueID: uuid.New(), BuildingType: support.Marketplace, Slot: 20, NewLevel: 3},
		&events.MerchantsSent{WorldID: world, TradeID: trade, FromVillageID: a, ToVillageID: b, Resources: support.Resources{1500, 0, 0, 0}, MerchantCount: 2, DepartureTick: 10, ArrivalTick: 40},
	)
	va, vb := villages[a], villages[b]
	if va.Merchants() != 3 || va.MerchantsAvailable() != 1 || va.MerchantCapacity() != 1000 || len(va.Outgoing) != 1 || va.Outgoing[0].ReturnTick != 70 {
		t.Errorf("sender: merchants %d/%d, capacity %d, outgoing %+v", va.MerchantsAvailable(), va.Merchants(), va.MerchantCapacity(), va.Outgoing)
	}
	if len(vb.Incoming) != 1 {
		t.Errorf("receiver incoming = %+v", vb.Incoming)
	}
	apply(t,
		&events.VillageCreated{WorldID: world, VillageID: a, Tribe: support.Teutons},
		&events.VillageCreated{WorldID: world, VillageID: b, Tribe: support.Roman},
		&events.BuildingCompleted{WorldID: world, VillageID: a, QueueID: uuid.New(), BuildingType: support.Marketplace, Slot: 20, NewLevel: 3},
		&events.MerchantsSent{WorldID: world, TradeID: trade, FromVillageID: a, ToVillageID: b, Resources: support.Resources{1500, 0, 0, 0}, MerchantCount: 2, DepartureTick: 10, ArrivalTick: 40},
		&events.MerchantsArrived{WorldID: world, TradeID: trade, FromVillageID: a, ToVillageID: b, Resources: support.Resources{1500, 0, 0, 0}, MerchantCount: 2},
		&events.ResourcesReceived{WorldID: world, VillageID: b, FromVillageID: a, Amount: support.Resources{1500, 0, 0, 0}},
		&events.MerchantsReturned{WorldID: world, TradeID: trade, VillageID: a, MerchantCount: 2},
	)
	va, vb = villages[a], villages[b]
	if va.MerchantsAvailable() != 3 || len(va.Outgoing) != 0 || len(vb.Incoming) != 0 || vb.Resources[0] != 800 {
		t.Errorf("after the trip: sender %d merchants, outgoing %+v; receiver incoming %+v, wood %d (capped at 800)", va.MerchantsAvailable(), va.Outgoing, vb.Incoming, vb.Resources[0])
	}
}
