package troop_arrival

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var wid, vid, attacker, defender, attackerVillage = uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()

func apply(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func village(troops support.Troops, extra ...cqrs.Event) state {
	evts := []cqrs.Event{&events.VillageCreated{WorldID: wid, VillageID: vid, PlayerID: defender, Tribe: support.Gual, ResourceFieldLayout: support.ResourceFieldLayout(3)}}
	for tt, n := range troops {
		evts = append(evts, &events.TroopTrainingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), TroopType: tt, Amount: int(n)})
	}
	return apply(append(evts, extra...)...)
}

func attack(troops support.Troops, raid bool) ResolveBattleCommand {
	return ResolveBattleCommand{WorldID: wid, VillageID: vid, MovementID: uuid.New(), AttackerVillage: attackerVillage, AttackerPlayer: attacker, AttackerTribe: support.Roman, Attacker: support.Army{Troops: troops}, AttackerPop: 50, Raid: raid, CurrentTick: 500}
}

func TestRaidOnAnEmptyVillageLoots(t *testing.T) {
	s := village(nil, &events.ResourcesReceived{WorldID: wid, VillageID: vid, Amount: support.Resources{250, 250, 250, 250}}) // 1000 each
	evts, err := decideBattle(s, attack(support.Troops{support.Legionnaire: 10}, true))
	if err != nil {
		t.Fatal(err)
	}
	battle := evts[0].(*events.BattleResolved)
	if !battle.AttackerWon || battle.AttackerTroopsAfter[support.Legionnaire] != 10 || !battle.Raid {
		t.Fatalf("battle = %+v", battle)
	}
	// 10 Legionnaires carry 500: 125 of each resource.
	if battle.ResourcesLooted != (support.Resources{125, 125, 125, 125}) {
		t.Errorf("loot = %v", battle.ResourcesLooted)
	}
	raided := evts[1].(*events.ResourcesRaided)
	if raided.Amount != battle.ResourcesLooted {
		t.Errorf("ResourcesRaided = %+v", raided)
	}
	s = evolve(s, &cqrs.Envelope{Event: battle})
	if again, _ := decideBattle(s, ResolveBattleCommand{WorldID: wid, VillageID: vid, MovementID: battle.MovementID}); again != nil {
		t.Errorf("fought twice")
	}
}

func TestDefendersAndReinforcementsTakeLosses(t *testing.T) {
	movement := uuid.New()
	s := village(support.Troops{support.Phalanx: 100}, &events.ReinforcementArrived{WorldID: wid, MovementID: movement, FromVillageID: uuid.New(), ToVillageID: vid, Troops: support.Troops{support.Praetorian: 100}})
	evts, err := decideBattle(s, attack(support.Troops{support.Imperian: 100}, false))
	if err != nil {
		t.Fatal(err)
	}
	battle := evts[0].(*events.BattleResolved)
	// 7000 attack against 4000 + 6500 defence: the defender wins; the
	// attacker dies, the defenders lose a share.
	if battle.AttackerWon || len(battle.AttackerTroopsAfter) != 0 || battle.DefenderTroopsBefore[support.Phalanx] != 100 || battle.DefenderTroopsAfter[support.Phalanx] >= 100 {
		t.Fatalf("battle = %+v", battle)
	}
	if lost := battle.ReinforcementLosses[movement][support.Praetorian]; lost <= 0 || lost >= 100 {
		t.Errorf("reinforcement losses = %v", battle.ReinforcementLosses)
	}
	killed := evts[1].(*events.TroopsKilled)
	if killed.Troops[support.Phalanx] != 100-battle.DefenderTroopsAfter[support.Phalanx] {
		t.Errorf("TroopsKilled = %+v", killed)
	}
	s = evolve(s, &cqrs.Envelope{Event: battle})
	if s.reinforcements[movement].troops[support.Praetorian] != 100-battle.ReinforcementLosses[movement][support.Praetorian] {
		t.Errorf("stationed after the battle: %v", s.reinforcements[movement].troops)
	}
}

func TestRamsAndCatapultsDamage(t *testing.T) {
	s := village(nil,
		&events.BuildingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), BuildingType: support.Palisade, Slot: 40, NewLevel: 3},
		&events.BuildingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), BuildingType: support.Warehouse, Slot: 20, NewLevel: 5},
	)
	cmd := attack(support.Troops{support.Legionnaire: 300, support.RomanRam: 40, support.FireCatapult: 40}, false)
	cmd.CatapultTarget = support.Warehouse
	evts, err := decideBattle(s, cmd)
	if err != nil {
		t.Fatal(err)
	}
	var wall *events.WallDamaged
	var destroyed *events.BuildingDestroyed
	for _, e := range evts {
		switch ev := e.(type) {
		case *events.WallDamaged:
			wall = ev
		case *events.BuildingDestroyed:
			destroyed = ev
		}
	}
	if wall == nil || wall.NewLevel >= 3 || destroyed == nil || destroyed.ToLevel >= 5 || destroyed.Slot != 20 {
		t.Errorf("wall %+v, destroyed %+v", wall, destroyed)
	}
}

func TestReinforceIsIdempotent(t *testing.T) {
	s := village(nil)
	cmd := ReinforceCommand{WorldID: wid, VillageID: vid, MovementID: uuid.New(), FromVillageID: attackerVillage, FromPlayerID: attacker, Troops: support.Troops{support.Legionnaire: 5}}
	evts, err := decideReinforce(s, cmd)
	if err != nil || len(evts) != 1 {
		t.Fatalf("reinforce: %v, %v", evts, err)
	}
	s = evolve(s, &cqrs.Envelope{Event: evts[0]})
	if again, _ := decideReinforce(s, cmd); again != nil {
		t.Errorf("stationed twice")
	}
}
