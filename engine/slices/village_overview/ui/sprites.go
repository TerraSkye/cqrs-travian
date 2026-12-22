// Package ui renders the village_overview read model with the original
// client's markup, so its CSS sprites (gpack/travian_default) draw the
// village: the resource bar, the resource fields of dorf1, the production
// table and the village centre of dorf2.
package ui

import (
	"cqrs-travian/engine/support"
	"strconv"
)

// legacyID maps a building type to the building id of the original client,
// which its CSS classes (g15, rf3, …) are numbered by.
var legacyID = map[support.BuildingType]int{
	support.Woodcutter: 1, support.ClayPit: 2, support.IronMine: 3, support.Cropland: 4,
	support.Sawmill: 5, support.Brickyard: 6, support.IronFoundry: 7, support.GrainMill: 8,
	support.Bakery: 9, support.Warehouse: 10, support.Granary: 11, support.Blacksmith: 12,
	support.Armoury: 13, support.TournamentSquare: 14, support.MainBuilding: 15, support.RallyPoint: 16,
	support.Marketplace: 17, support.Embassy: 18, support.Barracks: 19, support.Stable: 20,
	support.Workshop: 21, support.Academy: 22, support.Cranny: 23, support.TownHall: 24,
	support.Residence: 25, support.Palace: 26, support.Treasury: 27, support.TradeOffice: 28,
	support.GreatBarracks: 29, support.GreatStable: 30, support.StonemasonsLodge: 34,
	support.Brewery: 35, support.Trapper: 36, support.HerosMansion: 37, support.GreatWarehouse: 38,
	support.GreatGranary: 39, support.WonderOfTheWorld: 40, support.HorseDrinkingTrough: 41,
	support.GreatWorkshop: 42, support.CityWall: 31, support.EarthWall: 32, support.Palisade: 33,
}

// spriteClass is the sprite class of a building in the village centre:
// "g15" for a Main Building, "g15b" while it is being upgraded, "iso" for
// an empty site.
func spriteClass(buildingType support.BuildingType, upgrading bool) string {
	id, ok := legacyID[buildingType]
	if !ok {
		return "iso"
	}
	class := "g" + strconv.Itoa(id)
	if upgrading {
		class += "b"
	}
	return class
}

// hotspot is a clickable area on the village map, with the coordinates of
// the original client's image maps (Templates/field.tpl $coorarray and
// Templates/dorf2.tpl), so the areas line up with the sprites.
type hotspot struct {
	Slot   int
	Shape  string
	Coords string
}

var fieldHotspots = []hotspot{
	{1, "circle", "101,33,28"}, {2, "circle", "165,32,28"}, {3, "circle", "224,46,28"}, {4, "circle", "46,63,28"},
	{5, "circle", "138,74,28"}, {6, "circle", "203,94,28"}, {7, "circle", "262,86,28"}, {8, "circle", "31,117,28"},
	{9, "circle", "83,110,28"}, {10, "circle", "214,142,28"}, {11, "circle", "269,146,28"}, {12, "circle", "42,171,28"},
	{13, "circle", "93,164,28"}, {14, "circle", "160,184,28"}, {15, "circle", "239,199,28"}, {16, "circle", "87,217,28"},
	{17, "circle", "140,231,28"}, {18, "circle", "190,232,28"},
}

var buildingHotspots = []hotspot{
	{19, "poly", "53,91,91,71,127,91,91,112"},
	{20, "poly", "136,66,174,46,210,66,174,87"},
	{21, "poly", "196,56,234,36,270,56,234,77"},
	{22, "poly", "270,69,308,49,344,69,308,90"},
	{23, "poly", "327,117,365,97,401,117,365,138"},
	{24, "poly", "14,129,52,109,88,129,52,150"},
	{25, "poly", "97,137,135,117,171,137,135,158"},
	{26, "poly", "182,119,182,65,257,65,257,119,220,140"},
	{27, "poly", "337,156,375,136,411,156,375,177"},
	{28, "poly", "2,199,40,179,76,199,40,220"},
	{29, "poly", "129,164,167,144,203,164,167,185"},
	{30, "poly", "92,189,130,169,166,189,130,210"},
	{31, "poly", "342,216,380,196,416,216,380,237"},
	{32, "poly", "22,238,60,218,96,238,60,259"},
	{33, "poly", "167,232,205,212,241,232,205,253"},
	{34, "poly", "290,251,328,231,364,251,328,272"},
	{35, "poly", "95,273,133,253,169,273,133,294"},
	{36, "poly", "222,284,260,264,296,284,260,305"},
	{37, "poly", "80,306,118,286,154,306,118,327"},
	{38, "poly", "199,316,237,296,273,316,237,337"},
	{39, "poly", "270,158,303,135,316,155,318,178,304,211,288,227,263,238,250,215"},
}

// wallHotspots are the wall's (slot 40) areas on the centre's map2, around
// the buildings; map1 adds two circles over the whole village.
var wallHotspots = []string{
	"312,338,347,338,377,320,406,288,421,262,421,222,396,275,360,311",
	"49,338,0,274,0,240,33,286,88,338",
	"0,144,34,88,93,39,181,15,252,15,305,31,358,63,402,106,421,151,421,93,378,47,280,0,175,0,78,28,0,92",
}

// slotTitle is the hover text of a slot: "Woodcutter Level 3", "Building
// site", with "(upgrade in progress)" when a job is queued for it.
func slotTitle(buildingType support.BuildingType, level int, upgrading bool) string {
	title := "Building site"
	if buildingType != 0 {
		title = buildingType.Name() + " Level " + strconv.Itoa(level)
	}
	if upgrading {
		title += " (upgrade in progress)"
	}
	return title
}

func itoa(i int) string     { return strconv.Itoa(i) }
func i64toa(i int64) string { return strconv.FormatInt(i, 10) }
