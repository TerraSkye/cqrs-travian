package resolve_oasis_raid

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var wid, oid, attacker, attackerVillage = uuid.New(), uuid.New(), uuid.New(), uuid.New()

func apply(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func spawned(animals support.Troops, tick int64) *events.OasisAnimalsSpawned {
	return &events.OasisAnimalsSpawned{WorldID: wid, OasisID: oid, Animals: animals, TileID: 5, Layout: 1, Speed: 1, Tick: tick}
}

func raid(troops support.Troops, tick int64) Command {
	return Command{WorldID: wid, OasisID: oid, MovementID: uuid.New(), AttackerVillage: attackerVillage, AttackerPlayer: attacker, AttackerTribe: support.Roman, Attacker: support.Army{Troops: troops}, AttackerPop: 100, CurrentTick: tick}
}

func TestRaidFightsTheAnimalsAndLoots(t *testing.T) {
	s := apply(spawned(support.Troops{support.WildBoar: 2}, 0))
	evts, err := decide(s, raid(support.Troops{support.EquitesImperatoris: 50}, 100))
	if err != nil {
		t.Fatal(err)
	}
	battle := evts[0].(*events.BattleResolved)
	raided := evts[1].(*events.OasisRaided)
	if !battle.AttackerWon || !battle.Raid || battle.DefenderVillage != oid || battle.DefenderTroopsBefore[support.WildBoar] != 2 || battle.ResolvedTick != 100 {
		t.Fatalf("battle = %+v", battle)
	}
	if battle.AttackerTroopsAfter[support.EquitesImperatoris] == 0 || battle.AttackerTroopsAfter[support.EquitesImperatoris] > 50 {
		t.Errorf("survivors = %v", battle.AttackerTroopsAfter)
	}
	// Two boars against 50 riders die; the oasis is left empty.
	if raided.AnimalsKilled[support.WildBoar] != 2 || len(raided.Animals) != 0 || battle.DefenderTroopsAfter[support.WildBoar] != 0 {
		t.Errorf("animals: killed %v left %v", raided.AnimalsKilled, raided.Animals)
	}
	// The stock is full (800 each): the survivors take what they carry,
	// evenly.
	total := int64(0)
	for i, n := range battle.ResourcesLooted {
		total += n
		if raided.Stock[i] != 800-n {
			t.Errorf("stock after = %v for loot %v", raided.Stock, battle.ResourcesLooted)
		}
	}
	if total == 0 || total > battle.AttackerTroopsAfter[support.EquitesImperatoris]*100 || raided.ResourcesLooted != battle.ResourcesLooted {
		t.Errorf("loot = %v (total %d)", battle.ResourcesLooted, total)
	}
	// Fought once.
	s = apply(spawned(support.Troops{support.WildBoar: 2}, 0), raided)
	if again, err := decide(s, Command{OasisID: oid, MovementID: raided.MovementID, CurrentTick: 200}); err != nil || again != nil {
		t.Errorf("fought twice: %v %v", again, err)
	}
}

func TestRaidOnAnUnspawnedOasisRefuses(t *testing.T) {
	if _, err := decide(initialState(), raid(support.Troops{support.Legionnaire: 1}, 1)); err != ErrOasisNotSpawned {
		t.Errorf("err = %v", err)
	}
}

func TestAnimalsGrowBackAndTheStockRefills(t *testing.T) {
	// An oasis emptied by a raid at tick 0 (one boar left), raided again
	// one regrowth period later: the boars grew by the average roll (9),
	// the wolves and bears appeared (2 each), and the stock refilled by
	// 40 × 12 hours = 480 each.
	first := &events.OasisRaided{WorldID: wid, OasisID: oid, MovementID: uuid.New(), Animals: support.Troops{support.WildBoar: 1}, Stock: support.Resources{0, 100, 800, 300}, Tick: 0}
	s := apply(spawned(support.Troops{support.WildBoar: 9}, 0), first)
	if got := s.animalsAt(support.NatureRegrowthSeconds - 1); got[support.WildBoar] != 1 || got[support.Wolf] != 0 {
		t.Errorf("before the period: %v", got)
	}
	got := s.animalsAt(support.NatureRegrowthSeconds)
	if got[support.WildBoar] != 10 || got[support.Wolf] != 2 || got[support.Bear] != 2 {
		t.Errorf("after one period: %v", got)
	}
	if stock := s.stockAt(support.NatureRegrowthSeconds); stock != (support.Resources{480, 580, 800, 780}) {
		t.Errorf("stock = %v", stock)
	}
	// The raid at that tick fights the grown animals and records the new
	// checkpoint.
	evts, err := decide(s, raid(support.Troops{support.EquitesImperatoris: 200}, support.NatureRegrowthSeconds))
	if err != nil {
		t.Fatal(err)
	}
	battle := evts[0].(*events.BattleResolved)
	if battle.DefenderTroopsBefore[support.WildBoar] != 10 || battle.DefenderTroopsBefore[support.Wolf] != 2 {
		t.Errorf("fought %v", battle.DefenderTroopsBefore)
	}
	raided := evts[1].(*events.OasisRaided)
	if raided.Tick != support.NatureRegrowthSeconds || raided.Stock[2] != 800-battle.ResourcesLooted[2] {
		t.Errorf("checkpoint = %+v", raided)
	}
}

func TestALostRaidTakesNothing(t *testing.T) {
	s := apply(spawned(support.Troops{support.Bear: 30, support.Crocodile: 20}, 0))
	evts, err := decide(s, raid(support.Troops{support.Legionnaire: 1}, 10))
	if err != nil {
		t.Fatal(err)
	}
	battle := evts[0].(*events.BattleResolved)
	if battle.AttackerWon || battle.ResourcesLooted != (support.Resources{}) {
		t.Errorf("battle = %+v", battle)
	}
	if raided := evts[1].(*events.OasisRaided); raided.Stock != (support.Resources{800, 800, 800, 800}) || raided.Animals[support.Bear] != 30 {
		t.Errorf("raided = %+v", raided)
	}
}
