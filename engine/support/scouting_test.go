package support

import (
	"math"
	"testing"
)

func TestScoutingIsFreeWhenUndetected(t *testing.T) {
	out := Scouting(ScoutInput{
		Attacker: Army{Troops: Troops{EquitesLegati: 5}}, AttackerTribe: Roman, AttackerPop: 100,
		Defenders: []Army{{Troops: Troops{Praetorian: 500}}}, DefenderTribe: Roman, DefenderPop: 100, WallLevel: 10,
	})
	// Only the defender's scouts defend; without any the party is not
	// detected and loses nothing, however many other troops stand there.
	if out.Detected || out.LossRatio != 0 || out.Survivors[EquitesLegati] != 5 || out.AttackPoints != 175 {
		t.Errorf("outcome = %+v", out)
	}
}

func TestScoutingLossesFollowTheScoutRatio(t *testing.T) {
	tests := []struct {
		name          string
		sent, defend  int64
		wall          int
		wantDef       float64
		wantLossRatio float64
	}{
		// 10 scouts (350) against 10 scouts (200): (200/350)^1.5.
		{"fewer defenders", 10, 10, 0, 200, math.Pow(200/350.0, 1.5)},
		// More defence than attack: the whole party dies.
		{"outnumbered", 2, 10, 0, 200, 1},
		// A wall raises the scouts' defence (1.030^5 = 1.159) and adds 10.
		{"wall", 10, 10, 5, math.Round(200*1.159 + 10), math.Min(math.Pow((math.Round(200*1.159+10))/350, 1.5), 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := Scouting(ScoutInput{
				Attacker: Army{Troops: Troops{EquitesLegati: tt.sent}}, AttackerTribe: Roman, AttackerPop: 100,
				Defenders: []Army{{Troops: Troops{EquitesLegati: tt.defend}}}, DefenderTribe: Roman, DefenderPop: 100, WallLevel: tt.wall,
			})
			if !out.Detected || out.DefensePoints != tt.wantDef || math.Abs(out.LossRatio-tt.wantLossRatio) > 0.0001 {
				t.Errorf("outcome = %+v, want defence %v loss %.4f", out, tt.wantDef, tt.wantLossRatio)
			}
			if out.Losses[EquitesLegati] != int64(math.Round(tt.wantLossRatio*float64(tt.sent))) {
				t.Errorf("losses = %v", out.Losses)
			}
		})
	}
}

func TestScoutingReinforcementsScoutsDefendToo(t *testing.T) {
	out := Scouting(ScoutInput{
		Attacker: Army{Troops: Troops{Pathfinder: 10}}, AttackerTribe: Gual, AttackerPop: 100,
		Defenders: []Army{{Troops: Troops{Phalanx: 10}}, {Troops: Troops{Scout: 3}, ArmorLevels: map[TroopType]int{Scout: 10}}}, DefenderTribe: Roman, DefenderPop: 100,
	})
	// 3 scouts with armour 10: 20 + (20 + 300/7) × (1.007^10 − 1) each.
	want := math.Round(upgraded(ScoutDefence, 1, 10) * 3)
	if !out.Detected || out.DefensePoints != want {
		t.Errorf("outcome = %+v, want defence %v", out, want)
	}
}

func TestScoutAndChiefOf(t *testing.T) {
	if ScoutOf(Roman) != EquitesLegati || ScoutOf(Teutons) != Scout || ScoutOf(Gual) != Pathfinder || ScoutOf("") != 0 {
		t.Error("ScoutOf")
	}
	if ChiefOf(Roman) != Senator || ChiefOf(Teutons) != Chief || ChiefOf(Gual) != Chieftain || ChiefOf("") != 0 {
		t.Error("ChiefOf")
	}
}

func TestCrannyCapacityDoublesForGauls(t *testing.T) {
	plain := CrannyCapacity(Roman, []int{1, 1})
	gaul := CrannyCapacity(Gual, []int{1, 1})
	if plain <= 0 || gaul != 2*plain {
		t.Errorf("cranny %d / %d", plain, gaul)
	}
}
