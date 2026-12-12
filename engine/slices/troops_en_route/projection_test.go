package troops_en_route

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"
	"time"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

var req = automation.ClaimRequest{MaxPerKey: 10, Lease: time.Minute}

func newList(t *testing.T) (*TodoList, func(...cqrs.Event)) {
	t.Helper()
	list := NewTodoList()
	handler := NewProjection(list).Handler
	return list, func(evts ...cqrs.Event) {
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestAttackGoesThereAndSurvivorsComeBack(t *testing.T) {
	list, apply := newList(t)
	world, from, to, player, movement := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	apply(
		&events.VillageCreated{WorldID: world, VillageID: from, PlayerID: player, Tribe: support.Teutons},
		&events.BuildingCompleted{WorldID: world, VillageID: from, QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, NewLevel: 3},
		&events.TroopUpgradeCompleted{WorldID: world, VillageID: from, TroopType: support.Clubswinger, UpgradeType: support.WeaponUpgrade, NewLevel: 4},
		&events.TroopsSent{WorldID: world, MovementID: movement, FromVillageID: from, ToVillageID: to, Troops: support.Troops{support.Clubswinger: 20}, MovementType: support.MovementAttack, DepartureTick: 100, ArrivalTick: 400},
		&events.Tick{WorldID: world, TickCount: 400},
	)
	items, _ := list.Claim(t.Context(), req)
	if len(items) != 1 {
		t.Fatalf("claimed %d", len(items))
	}
	m := items[0].Item
	if m.Phase != ToTarget || m.FromPlayerID != player || m.AttackerTribe != support.Teutons || m.AttackerPop != support.Population(support.MainBuilding, 3) || m.WeaponLevels[support.Clubswinger] != 4 || m.CurrentTick != 400 {
		t.Fatalf("movement = %+v", m)
	}
	apply(
		&events.BattleResolved{WorldID: world, MovementID: movement, AttackerVillage: from, DefenderVillage: to, AttackerTroopsAfter: support.Troops{support.Clubswinger: 12}, ResourcesLooted: support.Resources{100, 0, 0, 0}, ResolvedTick: 400},
		&events.Tick{WorldID: world, TickCount: 699},
	)
	if items, _ := list.Claim(t.Context(), req); len(items) != 0 {
		t.Fatalf("due before the return: %+v", items)
	}
	apply(&events.Tick{WorldID: world, TickCount: 700})
	items, _ = list.Claim(t.Context(), req)
	if len(items) != 1 || items[0].Item.Phase != Returning || items[0].Item.Troops[support.Clubswinger] != 12 || items[0].Item.Resources[0] != 100 {
		t.Fatalf("return = %+v", items)
	}
	apply(&events.TroopsReturned{WorldID: world, MovementID: movement, VillageID: from})
	if items, _ := list.Claim(t.Context(), req); len(items) != 0 {
		t.Errorf("still listed after the return")
	}
	// A wiped-out attack never returns.
	wiped := uuid.New()
	apply(
		&events.TroopsSent{WorldID: world, MovementID: wiped, FromVillageID: from, ToVillageID: to, Troops: support.Troops{support.Clubswinger: 1}, MovementType: support.MovementRaid, DepartureTick: 700, ArrivalTick: 701},
		&events.BattleResolved{WorldID: world, MovementID: wiped, AttackerVillage: from, DefenderVillage: to, AttackerTroopsAfter: support.Troops{}, ResolvedTick: 701},
		&events.Tick{WorldID: world, TickCount: 5000},
	)
	if items, _ := list.Claim(t.Context(), req); len(items) != 0 {
		t.Errorf("a wiped-out attack is still listed: %+v", items)
	}
}

func TestScoutsGoThereAndComeBack(t *testing.T) {
	list, apply := newList(t)
	world, from, to, player, movement := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	apply(
		&events.VillageCreated{WorldID: world, VillageID: from, PlayerID: player, Tribe: support.Roman},
		&events.TroopsSent{WorldID: world, MovementID: movement, FromVillageID: from, ToVillageID: to, Troops: support.Troops{support.EquitesLegati: 5}, MovementType: support.MovementSpy, ScoutOption: support.ScoutDefences, DepartureTick: 100, ArrivalTick: 200},
		&events.Tick{WorldID: world, TickCount: 200},
	)
	items, _ := list.Claim(t.Context(), req)
	if len(items) != 1 || items[0].Item.MovementType != support.MovementSpy || items[0].Item.ScoutOption != support.ScoutDefences {
		t.Fatalf("claimed = %+v", items)
	}
	apply(
		&events.SpyMissionCompleted{WorldID: world, MovementID: movement, AttackerVillage: from, DefenderVillage: to, ScoutsSent: support.Troops{support.EquitesLegati: 5}, ScoutsLost: support.Troops{support.EquitesLegati: 2}, ResolvedTick: 200},
		&events.Tick{WorldID: world, TickCount: 300},
	)
	items, _ = list.Claim(t.Context(), req)
	if len(items) != 1 || items[0].Item.Phase != Returning || items[0].Item.Troops[support.EquitesLegati] != 3 {
		t.Fatalf("return = %+v", items)
	}
	apply(&events.TroopsReturned{WorldID: world, MovementID: movement, VillageID: from})
	// All scouts dead: nothing comes back.
	dead := uuid.New()
	apply(
		&events.TroopsSent{WorldID: world, MovementID: dead, FromVillageID: from, ToVillageID: to, Troops: support.Troops{support.EquitesLegati: 1}, MovementType: support.MovementSpy, DepartureTick: 300, ArrivalTick: 301},
		&events.SpyMissionCompleted{WorldID: world, MovementID: dead, AttackerVillage: from, DefenderVillage: to, ScoutsSent: support.Troops{support.EquitesLegati: 1}, ScoutsLost: support.Troops{support.EquitesLegati: 1}, ResolvedTick: 301},
		&events.Tick{WorldID: world, TickCount: 1000},
	)
	if items, _ := list.Claim(t.Context(), req); len(items) != 0 {
		t.Errorf("a dead party is still listed: %+v", items)
	}
}

func TestTheBattleGetsThePlayersAndVillages(t *testing.T) {
	list, apply := newList(t)
	world, from, second, to, player, other, movement := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	apply(
		&events.VillageCreated{WorldID: world, VillageID: from, PlayerID: player, Tribe: support.Roman},
		&events.VillageCreated{WorldID: world, VillageID: second, PlayerID: player, Tribe: support.Roman},
		&events.VillageCreated{WorldID: world, VillageID: to, PlayerID: other, Tribe: support.Gual},
		&events.BuildingCompleted{WorldID: world, VillageID: from, QueueID: uuid.New(), BuildingType: support.Residence, Slot: 25, NewLevel: 20},
		&events.BuildingCompleted{WorldID: world, VillageID: second, QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, NewLevel: 10},
		&events.BuildingCompleted{WorldID: world, VillageID: to, QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, NewLevel: 5},
		&events.CelebrationStarted{WorldID: world, VillageID: from, PlayerID: player, Type: support.GreatCelebration, EndTick: 900},
		// One settler party out: one of the two slots used.
		&events.TroopsSent{WorldID: world, MovementID: uuid.New(), FromVillageID: from, ToVillageID: uuid.New(), Troops: support.Troops{support.RomanSettler: 3}, MovementType: support.MovementSettle, DepartureTick: 0, ArrivalTick: 50},
		&events.TroopsSent{WorldID: world, MovementID: movement, FromVillageID: from, ToVillageID: to, Troops: support.Troops{support.Legionnaire: 10, support.Senator: 1}, MovementType: support.MovementAttack, DepartureTick: 100, ArrivalTick: 400},
		&events.Tick{WorldID: world, TickCount: 400},
	)
	items, _ := list.Claim(t.Context(), req)
	if len(items) != 1 {
		t.Fatalf("claimed %d", len(items))
	}
	m := items[0].Item
	if m.AttackerVillages != 2 || m.AttackerFreeExpansionSlots != 1 || !m.AttackerCelebrating || m.DefenderVillages != 1 {
		t.Errorf("movement = %+v", m)
	}
	if m.AttackerPop != support.Population(support.Residence, 20)+support.Population(support.MainBuilding, 10) || m.DefenderPop != support.Population(support.MainBuilding, 5) {
		t.Errorf("populations: attacker %d, defender %d", m.AttackerPop, m.DefenderPop)
	}
	// The conquest: the party is to be recorded as stationed, minus the
	// settled chief, then the village counts for its new owner.
	apply(
		&events.BattleResolved{WorldID: world, MovementID: movement, AttackerVillage: from, DefenderVillage: to, AttackerTroopsAfter: support.Troops{support.Legionnaire: 8, support.Senator: 1}, Conquered: true, ResolvedTick: 400},
		&events.VillageConquered{WorldID: world, VillageID: to, PreviousOwnerID: other, NewOwnerID: player, Tribe: support.Roman, Tick: 400},
		&events.ReinforcementArrived{WorldID: world, MovementID: movement, FromVillageID: from, ToVillageID: to, Troops: support.Troops{support.Legionnaire: 8}},
	)
	items, _ = list.Claim(t.Context(), req)
	if len(items) != 1 || items[0].Item.Phase != Conquered || items[0].Item.Troops[support.Senator] != 0 || items[0].Item.Troops[support.Legionnaire] != 8 || items[0].Item.AttackerVillages != 3 {
		t.Fatalf("conquered = %+v", items)
	}
	apply(&events.ConquestCompleted{WorldID: world, MovementID: movement, VillageID: from, ConqueredVillageID: to})
	if items, _ := list.Claim(t.Context(), req); len(items) != 0 {
		t.Errorf("still listed after the conquest was recorded")
	}
	// The conquest used the last expansion slot.
	next := uuid.New()
	apply(
		&events.TroopsSent{WorldID: world, MovementID: next, FromVillageID: from, ToVillageID: to, Troops: support.Troops{support.Legionnaire: 1}, MovementType: support.MovementRaid, DepartureTick: 400, ArrivalTick: 401},
		&events.CelebrationCompleted{WorldID: world, VillageID: from, PlayerID: player, Type: support.GreatCelebration},
		&events.Tick{WorldID: world, TickCount: 401},
	)
	items, _ = list.Claim(t.Context(), req)
	if len(items) != 1 || items[0].Item.AttackerFreeExpansionSlots != 0 || items[0].Item.AttackerCelebrating {
		t.Errorf("after the conquest: %+v", items)
	}
}
