package support

import "sort"

// CatapultsForTwoTargets is how many catapults an attack needs to aim at
// two buildings, with a Rally Point at level 20 (Units::procUnits).
const CatapultsForTwoTargets = 20

// RallyPointForTwoTargets is the Rally Point level that lets catapults
// aim at two buildings.
const RallyPointForTwoTargets = 20

// CatapultTargets lists the buildings catapults may be aimed at with a
// Rally Point at level (Units::procUnits): below 3 they only hit at
// random; from 3 the Warehouse, the Granary, the great storage buildings
// and the Wonder; from 5 also the fields and the production buildings;
// from 10 everything but the Cranny, the walls, the Stonemason's Lodge,
// the Trapper and the Horse Drinking Trough. The list is in the order of
// the building enum.
func CatapultTargets(rallyPoint int) []BuildingType {
	var out []BuildingType
	for t := Woodcutter; t <= Palisade; t++ {
		if CatapultTargetAllowed(rallyPoint, t) {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// CatapultTargetAllowed reports whether catapults may be aimed at
// buildingType with a Rally Point at level; 0 (random) is always allowed.
func CatapultTargetAllowed(rallyPoint int, buildingType BuildingType) bool {
	if buildingType == 0 {
		return true
	}
	if buildingType.Name() == "" {
		return false
	}
	switch {
	case rallyPoint >= 10:
		switch buildingType {
		case Cranny, StonemasonsLodge, Trapper, CityWall, EarthWall, Palisade, HorseDrinkingTrough:
			// Units.php:316 also reset anything above gid 40, the Trough.
			return false
		}
		return true
	case rallyPoint >= 5:
		switch buildingType {
		case Woodcutter, ClayPit, IronMine, Cropland, Sawmill, Brickyard, IronFoundry, GrainMill, Bakery,
			Warehouse, Granary, GreatWarehouse, GreatGranary, WonderOfTheWorld:
			return true
		}
		return false
	case rallyPoint >= 3:
		// Units.php:315-319 marks 1-37 invalid but the Warehouse and Granary,
		// which leaves the great storage buildings and the Wonder valid too.
		switch buildingType {
		case Warehouse, Granary, GreatWarehouse, GreatGranary, WonderOfTheWorld:
			return true
		}
		return false
	}
	return false
}

// CatapultTargetSlots is where the catapults land (Automation
// ::sendunitsComplete): the slots of the chosen building type that stand
// (level above 0), or, when none does or none was chosen, every standing
// building but the wall; the roll (0 or more, side-loaded) picks one of
// them. Slot 0 means nothing is left to destroy.
func CatapultTargetSlot(types map[int]BuildingType, levels map[int]int, target BuildingType, roll int) int {
	candidates := catapultCandidates(types, levels, target)
	if len(candidates) == 0 {
		candidates = catapultCandidates(types, levels, 0)
	}
	if len(candidates) == 0 {
		return 0
	}
	if roll < 0 {
		roll = -roll
	}
	return candidates[roll%len(candidates)]
}

func catapultCandidates(types map[int]BuildingType, levels map[int]int, target BuildingType) []int {
	var out []int
	for slot, level := range levels {
		if level <= 0 || slot == WallSlot || slot < 1 || slot > 40 {
			continue
		}
		if target != 0 && types[slot] != target {
			continue
		}
		out = append(out, slot)
	}
	sort.Ints(out)
	return out
}
