package support

import "testing"

func TestCatapultTargetAllowed(t *testing.T) {
	tests := []struct {
		rallyPoint int
		target     BuildingType
		want       bool
	}{
		{1, 0, true},
		{1, Warehouse, false},
		{3, Warehouse, true},
		{3, Granary, true},
		{4, Cropland, false},
		{5, Cropland, true},
		{5, Bakery, true},
		{5, GreatGranary, true},
		{5, WonderOfTheWorld, true},
		{5, MainBuilding, false},
		{9, Barracks, false},
		{10, Barracks, true},
		{10, MainBuilding, true},
		{20, Residence, true},
		{3, GreatWarehouse, true},
		{3, WonderOfTheWorld, true},
		{4, Woodcutter, false},
		{20, HorseDrinkingTrough, false},
		{20, Cranny, false},
		{20, StonemasonsLodge, false},
		{20, Trapper, false},
		{20, Palisade, false},
		{20, BuildingType(99), false},
	}
	for _, tt := range tests {
		if got := CatapultTargetAllowed(tt.rallyPoint, tt.target); got != tt.want {
			t.Errorf("RP %d %s: %v, want %v", tt.rallyPoint, tt.target.Name(), got, tt.want)
		}
	}
	if len(CatapultTargets(2)) != 0 || len(CatapultTargets(3)) != 5 || len(CatapultTargets(5)) != 14 {
		t.Errorf("targets: %d %d %d", len(CatapultTargets(2)), len(CatapultTargets(3)), len(CatapultTargets(5)))
	}
}

func TestCatapultTargetSlot(t *testing.T) {
	types := map[int]BuildingType{1: Woodcutter, 2: Woodcutter, 19: Warehouse, 20: Warehouse, 21: Cranny, 40: Palisade}
	levels := map[int]int{1: 3, 2: 0, 19: 2, 20: 4, 21: 1, 40: 5}
	tests := []struct {
		name   string
		target BuildingType
		roll   int
		want   int
	}{
		{"the roll picks among the chosen type", Warehouse, 0, 19},
		{"the roll wraps", Warehouse, 3, 20},
		{"a missing target picks any standing building", Granary, 0, 1},
		{"random", 0, 2, 20},
		{"never the wall", 0, 3, 21},
		{"a level 0 slot does not count", Woodcutter, 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CatapultTargetSlot(types, levels, tt.target, tt.roll); got != tt.want {
				t.Errorf("slot = %d, want %d", got, tt.want)
			}
		})
	}
	if CatapultTargetSlot(nil, nil, 0, 0) != 0 {
		t.Error("nothing left to destroy")
	}
}
