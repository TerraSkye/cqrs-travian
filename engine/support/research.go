package support

// ResearchRequirement describes the buildings needed to unlock research for
// a given troop type. Ported from GameEngine/Technology.php meetRRequirement.
//
// Only troop types requiring research are present in the table: for each
// tribe, the first (basic infantry) and last (settler) unit require no
// research at all (matches meetTRequirement's "always available" cases).
type ResearchRequirement struct {
	AcademyLevel      int
	SecondaryBuilding BuildingType
	SecondaryLevel    int
}

var researchRequirements = map[TroopType]ResearchRequirement{
	// Roman (1-10)
	2: {AcademyLevel: 1, SecondaryBuilding: Armoury, SecondaryLevel: 1},
	3: {AcademyLevel: 5, SecondaryBuilding: Blacksmith, SecondaryLevel: 1},
	4: {AcademyLevel: 5, SecondaryBuilding: Stable, SecondaryLevel: 1},
	5: {AcademyLevel: 5, SecondaryBuilding: Stable, SecondaryLevel: 5},
	6: {AcademyLevel: 15, SecondaryBuilding: Stable, SecondaryLevel: 10},
	7: {AcademyLevel: 10, SecondaryBuilding: Workshop, SecondaryLevel: 1},
	8: {AcademyLevel: 15, SecondaryBuilding: Workshop, SecondaryLevel: 10},
	9: {AcademyLevel: 20, SecondaryBuilding: RallyPoint, SecondaryLevel: 10},

	// Teuton (11-20)
	12: {AcademyLevel: 1, SecondaryBuilding: Barracks, SecondaryLevel: 3},
	13: {AcademyLevel: 3, SecondaryBuilding: Blacksmith, SecondaryLevel: 1},
	14: {AcademyLevel: 1, SecondaryBuilding: MainBuilding, SecondaryLevel: 5},
	15: {AcademyLevel: 1, SecondaryBuilding: Stable, SecondaryLevel: 3},
	16: {AcademyLevel: 15, SecondaryBuilding: Stable, SecondaryLevel: 10},
	17: {AcademyLevel: 10, SecondaryBuilding: Workshop, SecondaryLevel: 1},
	18: {AcademyLevel: 15, SecondaryBuilding: Workshop, SecondaryLevel: 10},
	19: {AcademyLevel: 20, SecondaryBuilding: RallyPoint, SecondaryLevel: 5},

	// Gaul (21-30)
	22: {AcademyLevel: 3, SecondaryBuilding: Blacksmith, SecondaryLevel: 1},
	23: {AcademyLevel: 5, SecondaryBuilding: Stable, SecondaryLevel: 1},
	24: {AcademyLevel: 5, SecondaryBuilding: Stable, SecondaryLevel: 3},
	25: {AcademyLevel: 5, SecondaryBuilding: Stable, SecondaryLevel: 5},
	26: {AcademyLevel: 15, SecondaryBuilding: Stable, SecondaryLevel: 10},
	27: {AcademyLevel: 10, SecondaryBuilding: Workshop, SecondaryLevel: 1},
	28: {AcademyLevel: 15, SecondaryBuilding: Workshop, SecondaryLevel: 10},
	29: {AcademyLevel: 20, SecondaryBuilding: RallyPoint, SecondaryLevel: 10},
}

// ResearchRequirementFor returns the building requirements to research
// troopType. Returns false if the troop type does not require research at
// all (basic infantry/settlers) or is not a recognised player troop.
func ResearchRequirementFor(troopType TroopType) (ResearchRequirement, bool) {
	req, ok := researchRequirements[troopType]
	return req, ok
}

type researchCostEntry struct {
	cost     Resources
	timeSecs int
}

// researchCost is ported from GameEngine/Data/resdata.php ($r2..$r29).
// Field order matches the project convention: {Wood, Clay, Iron, Crop}.
var researchCost = map[TroopType]researchCostEntry{
	2: {Resources{700, 620, 1480, 580}, 7080},
	3: {Resources{1000, 740, 1880, 640}, 7560},
	4: {Resources{940, 740, 360, 400}, 5880},
	5: {Resources{3400, 1860, 2760, 760}, 9720},
	6: {Resources{3400, 2660, 6600, 1240}, 12360},
	7: {Resources{5500, 1540, 4200, 580}, 15600},
	8: {Resources{5800, 5500, 5000, 700}, 28800},
	9: {Resources{15880, 13800, 36400, 22660}, 24475},

	12: {Resources{970, 380, 880, 400}, 5160},
	13: {Resources{880, 580, 1560, 580}, 5400},
	14: {Resources{1060, 500, 600, 460}, 5160},
	15: {Resources{2320, 1180, 2520, 610}, 9000},
	16: {Resources{2800, 2160, 4040, 640}, 10680},
	17: {Resources{6100, 1300, 3000, 580}, 14400},
	18: {Resources{5500, 4900, 5000, 520}, 28800},
	19: {Resources{18250, 13500, 20400, 16480}, 19425},

	22: {Resources{940, 700, 1680, 520}, 6120},
	23: {Resources{1120, 700, 360, 400}, 5880},
	24: {Resources{2200, 1900, 2040, 520}, 9240},
	25: {Resources{2260, 1420, 2440, 880}, 9480},
	26: {Resources{3100, 2580, 5600, 1180}, 11160},
	27: {Resources{5800, 2320, 2840, 610}, 16800},
	28: {Resources{5860, 5900, 5240, 700}, 28800},
	29: {Resources{15880, 22900, 25200, 22660}, 24475},
}

// ResearchCost returns the resource cost and duration (in seconds) to
// research troopType. Returns false if the troop type is not researchable.
//
// Note: the legacy formula additionally scales duration by the Academy's
// construction-speed attribute (time * academyAttri/100 / SPEED); this
// project's building slices do not yet model that per-level speed bonus
// either (see queue_building/demolish_building), so it is omitted here for
// consistency.
func ResearchCost(troopType TroopType) (Resources, int, bool) {
	entry, ok := researchCost[troopType]
	if !ok {
		return Resources{}, 0, false
	}
	return entry.cost, entry.timeSecs, true
}
