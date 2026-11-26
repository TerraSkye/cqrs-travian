package support

import "strconv"

// LevelNeed is one building a new building requires at a minimum level.
type LevelNeed struct {
	Type  BuildingType
	Level int
}

// Requirement is what a village must have before a building can be
// constructed, ported from Building::meetRequirement and
// Templates/Build/avaliable.tpl of the original client.
type Requirement struct {
	Needs          []LevelNeed
	Tribe          Tribe        // "" for every tribe
	CapitalOnly    bool         // only in the capital
	NonCapitalOnly bool         // only outside the capital
	RepeatAt       int          // another one may be built once the existing one reaches this level (0: never)
	Excludes       BuildingType // may not stand in the same village
	Unavailable    bool         // needs something this port does not model yet (artifacts)
}

var requirements = map[BuildingType]Requirement{
	MainBuilding:        {},
	RallyPoint:          {},
	Cranny:              {RepeatAt: 10},
	Warehouse:           {Needs: []LevelNeed{{MainBuilding, 1}}, RepeatAt: 20},
	Granary:             {Needs: []LevelNeed{{MainBuilding, 1}}, RepeatAt: 20},
	Embassy:             {Needs: []LevelNeed{{MainBuilding, 1}}},
	Sawmill:             {Needs: []LevelNeed{{Woodcutter, 10}, {MainBuilding, 5}}},
	Brickyard:           {Needs: []LevelNeed{{ClayPit, 10}, {MainBuilding, 5}}},
	IronFoundry:         {Needs: []LevelNeed{{IronMine, 10}, {MainBuilding, 5}}},
	GrainMill:           {Needs: []LevelNeed{{Cropland, 5}}},
	Bakery:              {Needs: []LevelNeed{{MainBuilding, 5}, {Cropland, 10}, {GrainMill, 5}}},
	Blacksmith:          {Needs: []LevelNeed{{Academy, 3}, {MainBuilding, 3}}},
	Armoury:             {Needs: []LevelNeed{{MainBuilding, 3}, {Academy, 1}}},
	TournamentSquare:    {Needs: []LevelNeed{{RallyPoint, 15}}},
	Marketplace:         {Needs: []LevelNeed{{MainBuilding, 3}, {Warehouse, 1}, {Granary, 1}}},
	Barracks:            {Needs: []LevelNeed{{MainBuilding, 3}, {RallyPoint, 1}}},
	Stable:              {Needs: []LevelNeed{{Blacksmith, 3}, {Academy, 5}}},
	Workshop:            {Needs: []LevelNeed{{Academy, 10}, {MainBuilding, 5}}},
	Academy:             {Needs: []LevelNeed{{MainBuilding, 3}, {Barracks, 3}}},
	TownHall:            {Needs: []LevelNeed{{Academy, 10}, {MainBuilding, 10}}},
	Residence:           {Needs: []LevelNeed{{MainBuilding, 5}}, Excludes: Palace},
	Palace:              {Needs: []LevelNeed{{Embassy, 1}, {MainBuilding, 5}}, Excludes: Residence},
	Treasury:            {Needs: []LevelNeed{{MainBuilding, 10}}},
	TradeOffice:         {Needs: []LevelNeed{{Marketplace, 20}, {Stable, 10}}},
	GreatBarracks:       {Needs: []LevelNeed{{Barracks, 20}}, NonCapitalOnly: true},
	GreatStable:         {Needs: []LevelNeed{{Stable, 20}}, NonCapitalOnly: true},
	GreatWorkshop:       {Needs: []LevelNeed{{Workshop, 20}}, NonCapitalOnly: true},
	StonemasonsLodge:    {Needs: []LevelNeed{{Palace, 3}, {MainBuilding, 5}}, CapitalOnly: true, Excludes: Residence},
	Brewery:             {Needs: []LevelNeed{{RallyPoint, 10}, {Granary, 20}}, Tribe: Teutons, CapitalOnly: true},
	Trapper:             {Needs: []LevelNeed{{RallyPoint, 1}}, Tribe: Gual, RepeatAt: 20},
	HerosMansion:        {Needs: []LevelNeed{{MainBuilding, 3}, {RallyPoint, 1}}},
	HorseDrinkingTrough: {Needs: []LevelNeed{{RallyPoint, 10}, {Stable, 20}}, Tribe: Roman},
	GreatWarehouse:      {Needs: []LevelNeed{{MainBuilding, 10}}, RepeatAt: 20, Unavailable: true},
	GreatGranary:        {Needs: []LevelNeed{{MainBuilding, 10}}, RepeatAt: 20, Unavailable: true},
	WonderOfTheWorld:    {Unavailable: true},
	CityWall:            {Tribe: Roman},
	EarthWall:           {Tribe: Teutons},
	Palisade:            {Tribe: Gual},
}

// RallyPointSlot is the only slot a Rally Point stands in, and the only
// building that stands there; WallSlot likewise for the tribe's wall.
const (
	RallyPointSlot = 39
	WallSlot       = 40
	// MainBuildingSlot is where a new village's Main Building stands.
	MainBuildingSlot = 26
	// ResourceFieldSlots is how many slots hold fields (1-18); the town
	// buildings stand on 19-MaxSlot.
	ResourceFieldSlots = 18
	MaxSlot            = 40
)

// IsResourceField reports whether buildingType is one of the four fields.
func IsResourceField(buildingType BuildingType) bool {
	return buildingType >= Woodcutter && buildingType <= Cropland
}

// IsTownBuilding reports whether buildingType stands in the village centre.
func IsTownBuilding(buildingType BuildingType) bool {
	_, ok := requirements[buildingType]
	return ok
}

// TownBuildings lists every town building type, in the order of the enum.
func TownBuildings() []BuildingType {
	var out []BuildingType
	for t := Sawmill; t <= Palisade; t++ {
		if IsTownBuilding(t) {
			out = append(out, t)
		}
	}
	return out
}

// VillageBuildings is what the requirement check reads from a village.
type VillageBuildings interface {
	// TypeLevel returns the highest level of buildingType in the village,
	// 0 when none stands there.
	TypeLevel(buildingType BuildingType) int
	// HasType reports whether buildingType stands in the village or is
	// queued to be built.
	HasType(buildingType BuildingType) bool
}

// FitsSlot reports whether buildingType may stand on a town slot: the
// Rally Point on RallyPointSlot and a wall on WallSlot, each only there,
// every other town building elsewhere.
func FitsSlot(buildingType BuildingType, slot int) bool {
	switch slot {
	case RallyPointSlot:
		return buildingType == RallyPoint
	case WallSlot:
		return IsWall(buildingType)
	}
	return IsTownBuilding(buildingType) && buildingType != RallyPoint && !IsWall(buildingType)
}

// Constructible reports whether a new buildingType can be started in a
// village of tribe, and otherwise what is missing, in words for the build
// page ("Main Building level 3").
func Constructible(buildingType BuildingType, v VillageBuildings, tribe Tribe, capital bool) (missing []string, ok bool) {
	req, known := requirements[buildingType]
	if !known || req.Unavailable || (req.Tribe != "" && req.Tribe != tribe) {
		return []string{"not available"}, false
	}
	if req.CapitalOnly && !capital {
		missing = append(missing, "only in the capital")
	}
	if req.NonCapitalOnly && capital {
		missing = append(missing, "not in the capital")
	}
	if v.HasType(buildingType) && !(req.RepeatAt > 0 && v.TypeLevel(buildingType) >= req.RepeatAt) {
		missing = append(missing, "already built")
	}
	if req.Excludes != 0 && v.HasType(req.Excludes) {
		missing = append(missing, "not together with a "+req.Excludes.Name())
	}
	for _, need := range req.Needs {
		if v.TypeLevel(need.Type) < need.Level {
			missing = append(missing, need.Type.Name()+" level "+strconv.Itoa(need.Level))
		}
	}
	return missing, len(missing) == 0
}
