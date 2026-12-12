package support

import (
	"math"
	"testing"
)

func TestBattleOverrunsAnEmptyVillage(t *testing.T) {
	out := Battle(BattleInput{
		Attacker: Army{Troops: Troops{Legionnaire: 100}}, AttackerTribe: Roman, AttackerPop: 100,
		DefenderTribe: Roman, DefenderPop: 100,
	})
	// 100 × 40 attack against the base defence of 10: the attacker wins
	// with a few losses, the defenders (none) lose everything.
	if !out.AttackerWon || out.AttackPoints != 4000 || out.DefensePoints != 10 {
		t.Fatalf("outcome = %+v", out)
	}
	if out.AttackerLosses[Legionnaire] != 0 || out.Survivors[Legionnaire] != 100 || out.Bounty != 5000 {
		t.Errorf("losses %v survivors %v bounty %d", out.AttackerLosses, out.Survivors, out.Bounty)
	}
}

func TestBattleLossesFollowTheRatio(t *testing.T) {
	// 100 Legionnaires (4000) against 100 Praetorians: infantry defence
	// 65 each = 6500 (+10 base, no wall): the defender wins; the attacker
	// loses everything, the defender (4000/6510)^1.5 ≈ 48%.
	out := Battle(BattleInput{
		Attacker: Army{Troops: Troops{Legionnaire: 100}}, AttackerTribe: Roman, AttackerPop: 100,
		Defenders: []Army{{Troops: Troops{Praetorian: 100}}}, DefenderTribe: Roman, DefenderPop: 100,
	})
	if out.AttackerWon || out.AttackerLossRatio != 1 {
		t.Fatalf("outcome = %+v", out)
	}
	want := math.Pow(4000/6510.0, 1.5)
	if math.Abs(out.DefenderLossRatio-want) > 0.001 || out.DefenderLosses[0][Praetorian] != int64(math.Round(want*100)) {
		t.Errorf("defender losses %.4f (want %.4f), %v", out.DefenderLossRatio, want, out.DefenderLosses)
	}
}

func TestRaidSharesLosses(t *testing.T) {
	out := Battle(BattleInput{
		Attacker: Army{Troops: Troops{Clubswinger: 50}}, AttackerTribe: Teutons, AttackerPop: 50,
		Defenders: []Army{{Troops: Troops{Phalanx: 50}}}, DefenderTribe: Gual, DefenderPop: 50, Raid: true,
	})
	// 2000 attack vs 2010 defence: nearly even, both sides lose about half.
	if out.AttackerLossRatio <= 0.4 || out.AttackerLossRatio >= 0.6 || out.DefenderLossRatio <= 0.4 || out.DefenderLossRatio >= 0.6 {
		t.Errorf("raid losses %.3f / %.3f", out.AttackerLossRatio, out.DefenderLossRatio)
	}
}

func TestWallAndSmithyRaiseDefence(t *testing.T) {
	plain := Battle(BattleInput{Attacker: Army{Troops: Troops{Legionnaire: 100}}, AttackerTribe: Roman, AttackerPop: 100, Defenders: []Army{{Troops: Troops{Praetorian: 10}}}, DefenderTribe: Roman, DefenderPop: 100})
	walled := Battle(BattleInput{Attacker: Army{Troops: Troops{Legionnaire: 100}}, AttackerTribe: Roman, AttackerPop: 100, Defenders: []Army{{Troops: Troops{Praetorian: 10}, ArmorLevels: map[TroopType]int{Praetorian: 10}}}, DefenderTribe: Roman, DefenderPop: 100, WallLevel: 10})
	if walled.DefensePoints <= plain.DefensePoints*1.3 {
		t.Errorf("wall 10 and armour 10 gave %v vs %v", walled.DefensePoints, plain.DefensePoints)
	}
}

func TestRamsBreakTheWall(t *testing.T) {
	out := Battle(BattleInput{Attacker: Army{Troops: Troops{Legionnaire: 500, RomanRam: 50}}, AttackerTribe: Roman, AttackerPop: 500, Defenders: []Army{{Troops: Troops{Praetorian: 10}}}, DefenderTribe: Roman, DefenderPop: 100, WallLevel: 5})
	if !out.AttackerWon || out.WallLevelAfter >= 5 {
		t.Errorf("wall after 50 rams: %d (won %v)", out.WallLevelAfter, out.AttackerWon)
	}
}

func TestSiegeEnginesIdleInARaid(t *testing.T) {
	in := BattleInput{Attacker: Army{Troops: Troops{Legionnaire: 500, RomanRam: 50, FireCatapult: 50}}, AttackerTribe: Roman, AttackerPop: 500, Defenders: []Army{{Troops: Troops{Praetorian: 10}}}, DefenderTribe: Roman, DefenderPop: 100, WallLevel: 5}
	attack := Battle(in)
	if attack.WallLevelAfter >= 5 || attack.CatapultDamage <= 0 {
		t.Errorf("attack: wall %d damage %v", attack.WallLevelAfter, attack.CatapultDamage)
	}
	in.Raid = true
	raid := Battle(in)
	if raid.WallLevelAfter != 5 || raid.CatapultDamage != 0 {
		t.Errorf("raid: wall %d damage %v", raid.WallLevelAfter, raid.CatapultDamage)
	}
	// Two rows share the damage: a level 10 building takes half of it.
	if NewBuildingLevel(10, attack.CatapultDamage/2) < NewBuildingLevel(10, attack.CatapultDamage) {
		t.Errorf("split damage hits harder")
	}
}

func TestLootSplitsEvenlyAndSparesTheCranny(t *testing.T) {
	got := Loot(1000, Resources{800, 300, 100, 50}, 100)
	// Beyond the cranny: 700/200/0/0 are open; 1000 split over 2 then 1.
	if got != (Resources{700, 200, 0, 0}) {
		t.Errorf("Loot = %v", got)
	}
	if got := Loot(10, Resources{3, 3, 3, 3}, 0); got != (Resources{3, 3, 2, 2}) {
		t.Errorf("small loot = %v", got)
	}
}
