package village_overview

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func project(t *testing.T, evs ...cqrs.Event) {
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
	project(t, &events.VillageCreated{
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
	project(t,
		&events.VillageCreated{WorldID: world, VillageID: village, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Brickyard, Slot: 20, NewLevel: 4},
	)
	if got := villages[village].FieldProduction(); got[1] != 10 { // 8 clay + 20%
		t.Errorf("clay with a level 4 Brickyard = %d, want 10", got[1])
	}
}

func TestBuildingQueueAndCompletion(t *testing.T) {
	world, village, queue := uuid.New(), uuid.New(), uuid.New()
	project(t,
		&events.VillageCreated{WorldID: world, VillageID: village, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.Tick{WorldID: world, TickCount: 10},
		&events.BuildingQueued{WorldID: world, VillageID: village, QueueID: queue, BuildingType: support.Warehouse, Slot: 20, ToLevel: 1, DurationTicks: 1},
		&events.ResourcesConsumed{WorldID: world, VillageID: village, Amount: support.Resources{130, 160, 90, 40}},
	)
	v := villages[village]
	if !v.Upgrading(20) || v.Slots[20].Type != support.Warehouse || len(v.Queue) != 1 || v.Queue[0].EndTick != 11 {
		t.Fatalf("after queueing: slot = %+v, queue = %+v", v.Slots[20], v.Queue)
	}
	if got := v.Stock(v.CurrentTick); got != (support.Resources{620, 590, 660, 710}) {
		t.Errorf("stock = %v after paying", got)
	}

	project(t,
		&events.VillageCreated{WorldID: world, VillageID: village, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingQueued{WorldID: world, VillageID: village, QueueID: queue, BuildingType: support.Warehouse, Slot: 20, ToLevel: 1, DurationTicks: 2000},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: queue, BuildingType: support.Warehouse, Slot: 20, NewLevel: 1},
		&events.ResourcesReceived{WorldID: world, VillageID: village, Amount: support.Resources{1000, 1000, 1000, 1000}},
	)
	v = villages[village]
	if v.Slots[20] != (Slot{Type: support.Warehouse, Level: 1}) || len(v.Queue) != 0 {
		t.Fatalf("after completion: slot = %+v, queue = %+v", v.Slots[20], v.Queue)
	}
	if got, want := v.Capacity(), (support.Resources{1200, 1200, 1200, 800}); got != want {
		t.Errorf("Capacity = %v, want %v", got, want)
	}
	// The stock is capped at capacity: 1750 wood does not fit in 1200, 1750 crop not in 800.
	if got, want := v.Stock(v.CurrentTick), (support.Resources{1200, 1200, 1200, 800}); got != want {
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
	project(t,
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
	project(t,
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
	project(t,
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
	project(t,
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
	project(t,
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
	project(t,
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

	project(t,
		&events.VillageCreated{WorldID: world, VillageID: village, Tribe: support.Roman},
		&events.TroopTrainingQueued{WorldID: world, VillageID: village, QueueID: batch, TroopType: support.Legionnaire, Amount: 2, DurationTicks: 1600, BuildingSlot: 20},
		&events.TroopTrainingCompleted{WorldID: world, VillageID: village, QueueID: batch, TroopType: support.Legionnaire, Amount: 2},
	)
	v = villages[village]
	if v.Troops[support.Legionnaire] != 2 || len(v.Training) != 0 {
		t.Errorf("after training: troops %v, training %+v", v.Troops, v.Training)
	}

	// Units finish one by one: a partial completion leaves the rest.
	project(t,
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
	project(t,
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
	project(t,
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
	project(t,
		&events.VillageCreated{WorldID: world, VillageID: village, Tribe: support.Roman},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Residence, Slot: 25, NewLevel: 10},
		&events.TroopTrainingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), TroopType: support.RomanSettler, Amount: 3},
		&events.TroopsSent{WorldID: world, FromVillageID: village, ToVillageID: target, ToX: 5, ToY: 5, Troops: support.Troops{support.RomanSettler: 3}, MovementType: support.MovementSettle, ArrivalTick: 900},
	)
	v = villages[village]
	if _, ok := v.CanFound(500, 1); ok || v.SettlersAtHome() != 0 || v.ExpansionsUsed != 1 || len(v.Settlers) != 1 {
		t.Errorf("after sending: settlers %d, used %d, parties %+v", v.SettlersAtHome(), v.ExpansionsUsed, v.Settlers)
	}
	project(t,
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
	project(t,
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
	project(t,
		&events.VillageCreated{WorldID: world, VillageID: a, Tribe: support.Teutons},
		&events.VillageCreated{WorldID: world, VillageID: b, Tribe: support.Roman},
		&events.BuildingCompleted{WorldID: world, VillageID: a, QueueID: uuid.New(), BuildingType: support.Marketplace, Slot: 20, NewLevel: 3},
		&events.MerchantsSent{WorldID: world, TradeID: trade, FromVillageID: a, ToVillageID: b, Resources: support.Resources{1500, 0, 0, 0}, MerchantCount: 2, DepartureTick: 10, ArrivalTick: 40},
		&events.MerchantsArrived{WorldID: world, TradeID: trade, FromVillageID: a, ToVillageID: b, Resources: support.Resources{1500, 0, 0, 0}, MerchantCount: 2},
		&events.ResourcesReceived{WorldID: world, VillageID: b, FromVillageID: a, Amount: support.Resources{1500, 0, 0, 0}},
		&events.MerchantsReturned{WorldID: world, TradeID: trade, VillageID: a, MerchantCount: 2},
	)
	va, vb = villages[a], villages[b]
	if va.MerchantsAvailable() != 3 || len(va.Outgoing) != 0 || len(vb.Incoming) != 0 || vb.Stock(vb.CurrentTick)[0] != 800 {
		t.Errorf("after the trip: sender %d merchants, outgoing %+v; receiver incoming %+v, wood %d (capped at 800)", va.MerchantsAvailable(), va.Outgoing, vb.Incoming, vb.Stock(vb.CurrentTick)[0])
	}
}

// The stock moves with the ticks without any event: the query settles the
// production since the last event, with the player's Plus bonus.
func TestTheStockIsSettledAtQueryTime(t *testing.T) {
	world, village, player := uuid.New(), uuid.New(), uuid.New()
	project(t,
		&events.VillageCreated{WorldID: world, VillageID: village, PlayerID: player, ResourceFieldLayout: support.ResourceFieldLayout(3), Tick: 100},
		&events.Tick{WorldID: world, TickCount: 3700},
	)
	rm, err := HandleQuery(t.Context(), Query{VillageID: village})
	if err != nil {
		t.Fatal(err)
	}
	// An hour at 8/8/8/12.
	if rm.Data.Resources != (support.Resources{758, 758, 758, 762}) || rm.Data.CurrentTick != 3700 {
		t.Errorf("stock after an hour = %v at tick %d", rm.Data.Resources, rm.Data.CurrentTick)
	}
	if villages[village].Balance != (support.Resources{750, 750, 750, 750}) {
		t.Errorf("the query settled the projection's village: %v", villages[village].Balance)
	}
	// A wood bonus raises it to 10 an hour, until it expires.
	project(t,
		&events.VillageCreated{WorldID: world, VillageID: village, PlayerID: player, ResourceFieldLayout: support.ResourceFieldLayout(3), Tick: 100},
		&events.PlusAccountActivated{WorldID: world, PlayerID: player, Feature: support.WoodBonus, ActivatedTick: 100, ExpiresTick: 5000},
		&events.Tick{WorldID: world, TickCount: 3700},
	)
	rm, _ = HandleQuery(t.Context(), Query{VillageID: village})
	if rm.Data.Resources[0] != 760 || rm.Data.Bonus != [4]int{25, 0, 0, 0} || rm.Data.Production()[0] != 10 {
		t.Errorf("with the wood bonus: stock %v, bonus %v, production %v", rm.Data.Resources, rm.Data.Bonus, rm.Data.Production())
	}
	project(t,
		&events.VillageCreated{WorldID: world, VillageID: village, PlayerID: player, ResourceFieldLayout: support.ResourceFieldLayout(3), Tick: 100},
		&events.PlusAccountActivated{WorldID: world, PlayerID: player, Feature: support.WoodBonus, ActivatedTick: 100, ExpiresTick: 3000},
		&events.Tick{WorldID: world, TickCount: 3700},
	)
	rm, _ = HandleQuery(t.Context(), Query{VillageID: village})
	if rm.Data.Resources[0] != 758 || rm.Data.Bonus != [4]int{} {
		t.Errorf("with the bonus expired: stock %v, bonus %v", rm.Data.Resources, rm.Data.Bonus)
	}
}

// The Rally Point names the villages at both ends of a movement, knows
// their map tiles, keeps the bounty of a returning party and follows the
// village's own troops stationed elsewhere.
func TestMovementsForTheRallyPoint(t *testing.T) {
	wid, a, b, raider, raid, reinf := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	oasis := support.OasisID(wid, 7)
	project(t,
		&events.WorldCreated{WorldID: wid, MapSize: 10},
		&events.VillageCreated{WorldID: wid, VillageID: a, PlayerID: raider, Name: "Alpha", Tribe: support.Teutons, Coordinate: world.NewCoordinate(1, 1)},
		&events.VillageCreated{WorldID: wid, VillageID: b, PlayerID: uuid.New(), Name: "Beta", Tribe: support.Roman, Coordinate: world.NewCoordinate(-2, 3)},
		&events.TroopsSent{WorldID: wid, MovementID: raid, FromVillageID: a, ToVillageID: oasis, TargetIsOasis: true, ToX: 4, ToY: 4, Troops: support.Troops{support.Clubswinger: 20}, MovementType: support.MovementRaid, DepartureTick: 0, ArrivalTick: 50},
		&events.TroopsSent{WorldID: wid, MovementID: reinf, FromVillageID: a, ToVillageID: b, ToX: -2, ToY: 3, Troops: support.Troops{support.Spearman: 5}, MovementType: support.MovementReinforce, DepartureTick: 0, ArrivalTick: 60},
	)
	va, _ := HandleQuery(t.Context(), Query{VillageID: a})
	if len(va.Data.TroopsOut) != 2 {
		t.Fatalf("out = %+v", va.Data.TroopsOut)
	}
	out := va.Data.TroopsOut[0]
	if out.FromName != "Alpha" || out.FromTribe != support.Teutons || out.ToName != support.OasisName || !out.TargetIsOasis || out.ToCoordinate != world.NewCoordinate(4, 4) || out.FromTileID == 0 || out.ToTileID == 0 || out.FromTileID == out.ToTileID {
		t.Errorf("raid = %+v", out)
	}
	if to := va.Data.TroopsOut[1]; to.ToName != "Beta" || to.ToTileID == 0 {
		t.Errorf("reinforcement = %+v", to)
	}
	vb, _ := HandleQuery(t.Context(), Query{VillageID: b})
	if in := vb.Data.TroopsIncoming; len(in) != 1 || in[0].FromName != "Alpha" || in[0].FromPlayerID != raider || in[0].FromTribe != support.Teutons {
		t.Errorf("incoming = %+v", in)
	}

	// The raid comes back with its bounty; the reinforcement arrives and
	// stands abroad, loses half in a battle there, then the rest.
	project(t,
		&events.WorldCreated{WorldID: wid, MapSize: 10},
		&events.VillageCreated{WorldID: wid, VillageID: a, PlayerID: raider, Name: "Alpha", Tribe: support.Teutons, Coordinate: world.NewCoordinate(1, 1)},
		&events.VillageCreated{WorldID: wid, VillageID: b, PlayerID: uuid.New(), Name: "Beta", Tribe: support.Roman, Coordinate: world.NewCoordinate(-2, 3)},
		&events.TroopsSent{WorldID: wid, MovementID: raid, FromVillageID: a, ToVillageID: oasis, TargetIsOasis: true, ToX: 4, ToY: 4, Troops: support.Troops{support.Clubswinger: 20}, MovementType: support.MovementRaid, DepartureTick: 0, ArrivalTick: 50},
		&events.TroopsSent{WorldID: wid, MovementID: reinf, FromVillageID: a, ToVillageID: b, ToX: -2, ToY: 3, Troops: support.Troops{support.Spearman: 4}, MovementType: support.MovementReinforce, DepartureTick: 0, ArrivalTick: 60},
		&events.BattleResolved{WorldID: wid, BattleID: uuid.New(), MovementID: raid, AttackerVillage: a, DefenderVillage: oasis, AttackerTroopsBefore: support.Troops{support.Clubswinger: 20}, AttackerTroopsAfter: support.Troops{support.Clubswinger: 18}, Raid: true, ResourcesLooted: support.Resources{100, 200, 300, 400}, ResolvedTick: 50},
		&events.ReinforcementArrived{WorldID: wid, MovementID: reinf, FromVillageID: a, FromPlayerID: raider, ToVillageID: b, Troops: support.Troops{support.Spearman: 4}, Tick: 60},
	)
	va, _ = HandleQuery(t.Context(), Query{VillageID: a})
	if out := va.Data.TroopsOut; len(out) != 1 || !out[0].Returning || out[0].Resources != (support.Resources{100, 200, 300, 400}) || out[0].ArrivalTick != 100 || out[0].Troops[support.Clubswinger] != 18 {
		t.Errorf("returning = %+v", out)
	}
	if abroad := va.Data.Abroad; len(abroad) != 1 || abroad[0].ToName != "Beta" || abroad[0].ToTileID == 0 || abroad[0].Troops[support.Spearman] != 4 {
		t.Errorf("abroad = %+v", abroad)
	}
	handler := NewProjector()
	if err := handler.Handle(t.Context(), &events.BattleResolved{WorldID: wid, BattleID: uuid.New(), MovementID: uuid.New(), AttackerVillage: uuid.New(), DefenderVillage: b, ReinforcementLosses: map[uuid.UUID]support.Troops{reinf: {support.Spearman: 2}}, ResolvedTick: 70}); err != nil {
		t.Fatal(err)
	}
	if abroad := villages[a].Abroad; len(abroad) != 1 || abroad[0].Troops[support.Spearman] != 2 {
		t.Errorf("after losses abroad = %+v", abroad)
	}
	if err := handler.Handle(t.Context(), &events.BattleResolved{WorldID: wid, BattleID: uuid.New(), MovementID: uuid.New(), AttackerVillage: uuid.New(), DefenderVillage: b, ReinforcementLosses: map[uuid.UUID]support.Troops{reinf: {support.Spearman: 2}}, ResolvedTick: 80}); err != nil {
		t.Fatal(err)
	}
	if len(villages[a].Abroad) != 0 || len(villages[b].Reinforcements) != 0 {
		t.Errorf("wiped out: abroad %+v, stationed %+v", villages[a].Abroad, villages[b].Reinforcements)
	}
}

// A stationed party sent partly back and then starved: the host's guests
// and the sender's troops abroad shrink, the walk home is a returning
// movement of the sender.
func TestStationedTroopsSentBackAndStarved(t *testing.T) {
	wid, a, b, reinf := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	back := uuid.New()
	project(t,
		&events.WorldCreated{WorldID: wid, MapSize: 10},
		&events.VillageCreated{WorldID: wid, VillageID: a, PlayerID: uuid.New(), Name: "Alpha", Tribe: support.Teutons, Coordinate: world.NewCoordinate(1, 1)},
		&events.VillageCreated{WorldID: wid, VillageID: b, PlayerID: uuid.New(), Name: "Beta", Tribe: support.Roman, Coordinate: world.NewCoordinate(-2, 3)},
		&events.TroopsSent{WorldID: wid, MovementID: reinf, FromVillageID: a, ToVillageID: b, ToX: -2, ToY: 3, Troops: support.Troops{support.Spearman: 10}, MovementType: support.MovementReinforce, DepartureTick: 0, ArrivalTick: 60},
		&events.ReinforcementArrived{WorldID: wid, MovementID: reinf, FromVillageID: a, ToVillageID: b, Troops: support.Troops{support.Spearman: 10}, Tick: 60},
		&events.ReinforcementRecalled{WorldID: wid, MovementID: reinf, ReturnMovementID: back, FromVillageID: a, ToVillageID: b, Troops: support.Troops{support.Spearman: 4}, ReturnTick: 130, Tick: 70},
	)
	va, _ := HandleQuery(t.Context(), Query{VillageID: a})
	if abroad := va.Data.Abroad; len(abroad) != 1 || abroad[0].Troops[support.Spearman] != 6 {
		t.Errorf("abroad = %+v", abroad)
	}
	if out := va.Data.TroopsOut; len(out) != 1 || out[0].MovementID != back || !out[0].Returning || out[0].ArrivalTick != 130 || out[0].ToName != "Beta" {
		t.Errorf("walk home = %+v", out)
	}
	vb, _ := HandleQuery(t.Context(), Query{VillageID: b})
	if r := vb.Data.Reinforcements; len(r) != 1 || r[0].Troops[support.Spearman] != 6 || vb.Data.Guests[support.Spearman] != 6 {
		t.Errorf("stationed = %+v, guests %v", r, vb.Data.Guests)
	}

	handler := NewProjector()
	if err := handler.Handle(t.Context(), &events.TroopsStarved{WorldID: wid, VillageID: b, Reinforcements: map[uuid.UUID]support.Troops{reinf: {support.Spearman: 6}}, Tick: 90}); err != nil {
		t.Fatal(err)
	}
	if len(villages[a].Abroad) != 0 || len(villages[b].Reinforcements) != 0 || villages[b].Guests[support.Spearman] != 0 {
		t.Errorf("starved: abroad %+v, stationed %+v", villages[a].Abroad, villages[b].Reinforcements)
	}
}

// A party called back turns round in its village's list and is no longer
// on its way to the target; a rename shows on the page.
func TestTroopsCalledBack(t *testing.T) {
	wid, a, b, raid := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	project(t,
		&events.WorldCreated{WorldID: wid, MapSize: 10},
		&events.VillageCreated{WorldID: wid, VillageID: a, PlayerID: uuid.New(), Name: "Alpha", Tribe: support.Teutons, Coordinate: world.NewCoordinate(1, 1)},
		&events.VillageCreated{WorldID: wid, VillageID: b, PlayerID: uuid.New(), Name: "Beta", Tribe: support.Roman, Coordinate: world.NewCoordinate(-2, 3)},
		&events.TroopsSent{WorldID: wid, MovementID: raid, FromVillageID: a, ToVillageID: b, ToX: -2, ToY: 3, Troops: support.Troops{support.Clubswinger: 10}, MovementType: support.MovementRaid, DepartureTick: 10, ArrivalTick: 500},
		&events.TroopsTurnedBack{WorldID: wid, MovementID: raid, VillageID: a, ToVillageID: b, Troops: support.Troops{support.Clubswinger: 10}, ReturnTick: 50, Tick: 30},
		&events.VillageRenamed{WorldID: wid, VillageID: a, OldName: "Alpha", NewName: "Aleph"},
	)
	va, _ := HandleQuery(t.Context(), Query{VillageID: a})
	if out := va.Data.TroopsOut; len(out) != 1 || !out[0].Returning || out[0].ArrivalTick != 50 {
		t.Errorf("out = %+v", out)
	}
	if va.Data.Name != "Aleph" {
		t.Errorf("name %q", va.Data.Name)
	}
	vb, _ := HandleQuery(t.Context(), Query{VillageID: b})
	if len(vb.Data.TroopsIncoming) != 0 {
		t.Errorf("still incoming: %+v", vb.Data.TroopsIncoming)
	}
}

// A job of the Plus waiting loop ends its time after the job ahead, is
// marked waiting and does not keep the workers busy; a reschedule moves
// it up; the query tells whether Plus runs.
func TestWaitingLoopJobs(t *testing.T) {
	wid, v, player, ahead, waiting := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	project(t,
		&events.WorldCreated{WorldID: wid, MapSize: 10},
		&events.VillageCreated{WorldID: wid, VillageID: v, PlayerID: player, Tribe: support.Gual, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.PlusAccountActivated{WorldID: wid, PlayerID: player, Feature: support.PlusAccount, ExpiresTick: 1000},
		&events.BuildingQueued{WorldID: wid, VillageID: v, QueueID: ahead, Slot: 1, BuildingType: support.Woodcutter, ToLevel: 1, StartTick: 10, DurationTicks: 50},
		&events.BuildingQueued{WorldID: wid, VillageID: v, QueueID: waiting, Slot: 2, BuildingType: support.ResourceFieldLayout(3)[1], ToLevel: 1, StartTick: 60, DurationTicks: 30, WaitsFor: ahead},
	)
	got, _ := HandleQuery(t.Context(), Query{VillageID: v})
	q := got.Data.Queue
	if len(q) != 2 || q[0].EndTick != 60 || q[0].Waiting || q[1].EndTick != 90 || !q[1].Waiting {
		t.Fatalf("queue %+v", q)
	}
	if !got.Data.Plus || !got.Data.QueueFull(3) || got.Data.CanWait(3) {
		t.Errorf("Plus %v, busy %v, may wait %v: want Plus, busy, no second waiting job", got.Data.Plus, got.Data.QueueFull(3), got.Data.CanWait(3))
	}
	handler := NewProjector()
	for _, e := range []cqrs.Event{
		&events.BuildingCancelled{WorldID: wid, VillageID: v, QueueID: ahead, Slot: 1, ToLevel: 1},
		&events.BuildingRescheduled{WorldID: wid, VillageID: v, QueueID: waiting, Slot: 2, ToLevel: 1, StartTick: 20, DurationTicks: 30},
	} {
		if err := handler.Handle(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	got, _ = HandleQuery(t.Context(), Query{VillageID: v})
	if q := got.Data.Queue; len(q) != 1 || q[0].EndTick != 50 || q[0].Waiting {
		t.Errorf("after the reschedule: %+v", q)
	}
	if !got.Data.CanWait(3) {
		t.Error("with the loop empty again a job may wait")
	}
}
