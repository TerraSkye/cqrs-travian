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

func TestAttackGoesThereAndSurvivorsComeBack(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	world, from, to, player, movement := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	req := automation.ClaimRequest{MaxPerKey: 10, Lease: time.Minute}
	apply := func(evts ...cqrs.Event) {
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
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
