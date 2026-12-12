package support

import (
	"math"
	"testing"
)

func TestChiefLoyaltyRange(t *testing.T) {
	if lo, hi := ChiefLoyaltyRange(Roman); lo != 20 || hi != 30 {
		t.Errorf("Roman %d-%d", lo, hi)
	}
	for _, tribe := range []Tribe{Teutons, Gual} {
		if lo, hi := ChiefLoyaltyRange(tribe); lo != 20 || hi != 25 {
			t.Errorf("%s %d-%d", tribe, lo, hi)
		}
	}
}

func TestLoyaltyReduction(t *testing.T) {
	tests := []struct {
		name           string
		rolls          []int
		attCel, defCel bool
		morale         float64
		brewery        bool
		want           float64
	}{
		{"one chief", []int{25}, false, false, 1, false, 25},
		{"two chiefs add up", []int{20, 30}, false, false, 1, false, 50},
		{"great celebration at home", []int{20}, true, false, 1, false, 25},
		{"great celebration at the target", []int{20}, false, true, 1, false, 15},
		{"morale bonus softens it", []int{30}, false, false, 1.5, false, 20},
		{"brewery halves it", []int{24}, false, false, 1, true, 12},
		{"no survivors", nil, false, false, 1, false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LoyaltyReduction(tt.rolls, tt.attCel, tt.defCel, tt.morale, tt.brewery); math.Abs(got-tt.want) > 0.0001 {
				t.Errorf("LoyaltyReduction = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLoyaltyRegenerates(t *testing.T) {
	tests := []struct {
		name    string
		loyalty float64
		level   int
		ticks   int64
		speed   int
		want    float64
	}{
		{"one point per level per hour", 50, 10, 3600, 1, 60},
		{"fast world", 50, 10, 360, 10, 60},
		{"capped at 100", 95, 20, 36000, 1, 100},
		{"nothing without a Residence", 50, 0, 36000, 1, 50},
		{"nothing without time", 50, 10, 0, 1, 50},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LoyaltyRegenerated(tt.loyalty, tt.level, tt.ticks, tt.speed); math.Abs(got-tt.want) > 0.0001 {
				t.Errorf("LoyaltyRegenerated = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConquestLevels(t *testing.T) {
	types := map[int]BuildingType{1: Woodcutter, 19: MainBuilding, 20: Brewery, 21: Cranny, 40: EarthWall}
	levels := map[int]int{1: 1, 19: 5, 20: 3, 21: 2, 40: 7, 22: 0}
	weaker := ConquestLevels(types, levels, false)
	if len(weaker) != 1 || weaker[0].Slot != 40 || weaker[0].To != 0 {
		t.Errorf("a weaker attacker only takes the wall: %+v", weaker)
	}
	stronger := ConquestLevels(types, levels, true)
	want := []SlotLevel{{1, Woodcutter, 1, 0}, {19, MainBuilding, 5, 4}, {20, Brewery, 3, 0}, {21, Cranny, 2, 1}, {40, EarthWall, 7, 0}}
	if len(stronger) != len(want) {
		t.Fatalf("stronger = %+v", stronger)
	}
	for i := range want {
		if stronger[i] != want[i] {
			t.Errorf("stronger[%d] = %+v, want %+v", i, stronger[i], want[i])
		}
	}
}
