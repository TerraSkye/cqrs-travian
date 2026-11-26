package support

type BuildingType int

const (
	Woodcutter BuildingType = iota + 1
	ClayPit
	IronMine
	Cropland
	Sawmill
	Brickyard
	IronFoundry
	GrainMill
	Bakery
	Warehouse
	Granary
	Blacksmith
	Armoury
	TournamentSquare
	RallyPoint
	Barracks
	Stable
	Workshop
	Academy
	GreatBarracks
	GreatStable
	GreatWorkshop
	Trapper
	HerosMansion
	MainBuilding
	Marketplace
	Embassy
	Cranny
	TownHall
	Residence
	Palace
	Treasury
	TradeOffice
	StonemasonsLodge
	Brewery
	GreatWarehouse
	GreatGranary
	HorseDrinkingTrough
	WonderOfTheWorld
	CityWall  // the Roman wall, on WallSlot
	EarthWall // the Teuton wall
	Palisade  // the Gaul wall
)

var buildingNames = map[BuildingType]string{
	Woodcutter: "Woodcutter", ClayPit: "Clay Pit", IronMine: "Iron Mine", Cropland: "Cropland",
	Sawmill: "Sawmill", Brickyard: "Brickyard", IronFoundry: "Iron Foundry", GrainMill: "Grain Mill",
	Bakery: "Bakery", Warehouse: "Warehouse", Granary: "Granary", Blacksmith: "Blacksmith",
	Armoury: "Armoury", TournamentSquare: "Tournament Square", RallyPoint: "Rally Point",
	Barracks: "Barracks", Stable: "Stable", Workshop: "Workshop", Academy: "Academy",
	GreatBarracks: "Great Barracks", GreatStable: "Great Stable", GreatWorkshop: "Great Workshop",
	Trapper: "Trapper", HerosMansion: "Hero's Mansion", MainBuilding: "Main Building",
	Marketplace: "Marketplace", Embassy: "Embassy", Cranny: "Cranny", TownHall: "Town Hall",
	Residence: "Residence", Palace: "Palace", Treasury: "Treasury", TradeOffice: "Trade Office",
	StonemasonsLodge: "Stonemason's Lodge", Brewery: "Brewery", GreatWarehouse: "Great Warehouse",
	GreatGranary: "Great Granary", HorseDrinkingTrough: "Horse Drinking Trough",
	WonderOfTheWorld: "Wonder of the World", CityWall: "City Wall", EarthWall: "Earth Wall",
	Palisade: "Palisade",
}

// Name is the building's display name, as the original client shows it
// (Building::procResType). Unknown types have an empty name.
func (b BuildingType) Name() string { return buildingNames[b] }

// storageCapacity is the capacity of a Warehouse or Granary per level 1-20,
// ported from buidata.php bid10/bid11 'attri'. Level 0 means none built.
var storageCapacity = []int64{1200, 1700, 2300, 3100, 4000, 5000, 6300, 7800, 9600, 11800, 14400, 17600, 21400, 25900, 31300, 37900, 45700, 55100, 66400, 80000}

// greatStorageCapacity is the same for the Great Warehouse and Great Granary
// (bid38/bid39).
var greatStorageCapacity = []int64{3600, 5100, 6900, 9300, 12000, 15000, 18900, 23400, 28800, 35400, 43200, 52800, 64200, 77700, 93900, 113700, 137100, 165300, 199200, 240000}

// BaseStorageCapacity is what a village stores of each resource without any
// Warehouse or Granary.
const BaseStorageCapacity int64 = 800

// StorageCapacity returns what a storage building at level adds to the
// village's capacity: a Warehouse or Great Warehouse to the wood, clay and
// iron capacity, a Granary or Great Granary to the crop capacity. Other
// building types and level 0 add nothing.
func StorageCapacity(buildingType BuildingType, level int) int64 {
	var table []int64
	switch buildingType {
	case Warehouse, Granary:
		table = storageCapacity
	case GreatWarehouse, GreatGranary:
		table = greatStorageCapacity
	default:
		return 0
	}
	if level < 1 || level > len(table) {
		return 0
	}
	return table[level-1]
}

// Population returns how many people a building at level houses: the sum
// of the Pop of every level up to it.
func Population(buildingType BuildingType, level int) int {
	levels, ok := buildingData[buildingType]
	if !ok {
		return 0
	}
	pop := 0
	for i := 1; i <= level && i < len(levels); i++ {
		pop += levels[i].Pop
	}
	return pop
}

// IsWall reports whether buildingType is a tribe's wall.
func IsWall(buildingType BuildingType) bool {
	return buildingType == CityWall || buildingType == EarthWall || buildingType == Palisade
}

// WallOf is the wall a tribe builds.
func WallOf(tribe Tribe) BuildingType {
	switch tribe {
	case Roman:
		return CityWall
	case Teutons:
		return EarthWall
	case Gual:
		return Palisade
	}
	return 0
}
