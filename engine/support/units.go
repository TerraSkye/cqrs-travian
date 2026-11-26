package support

import (
	"math"
)

// UnitStats holds the training cost and base training time for a troop type.
// Ported from GameEngine/Data/unitdata.php u1-u30.
type UnitStats struct {
	Wood        int64
	Clay        int64
	Iron        int64
	Crop        int64
	BaseTime    int // base training time in seconds at SPEED=1, building level 1
	Attack      int // unitdata.php 'atk'
	DefInfantry int // 'di'
	DefCavalry  int // 'dc'
	Speed       int // fields per hour
	Capacity    int // loot carried
	Upkeep      int // crop per hour ('pop')
}

// unitData maps TroopType to training cost and base time.
// TroopType 1-10 = Roman, 11-20 = Teuton, 21-30 = Gaul.
// Nature (31-40) and Natar (41-46) troops are not player-trainable.
var unitData = map[TroopType]UnitStats{
	Legionnaire:        {Wood: 120, Clay: 100, Iron: 150, Crop: 30, BaseTime: 1600, Attack: 40, DefInfantry: 35, DefCavalry: 50, Speed: 6, Capacity: 50, Upkeep: 1},
	Praetorian:         {Wood: 100, Clay: 130, Iron: 160, Crop: 70, BaseTime: 1760, Attack: 30, DefInfantry: 65, DefCavalry: 35, Speed: 5, Capacity: 20, Upkeep: 1},
	Imperian:           {Wood: 150, Clay: 160, Iron: 210, Crop: 80, BaseTime: 1920, Attack: 70, DefInfantry: 40, DefCavalry: 25, Speed: 7, Capacity: 50, Upkeep: 1},
	EquitesLegati:      {Wood: 140, Clay: 160, Iron: 20, Crop: 40, BaseTime: 1360, Attack: 0, DefInfantry: 20, DefCavalry: 10, Speed: 16, Capacity: 0, Upkeep: 2},
	EquitesImperatoris: {Wood: 550, Clay: 440, Iron: 320, Crop: 100, BaseTime: 2640, Attack: 120, DefInfantry: 65, DefCavalry: 50, Speed: 14, Capacity: 100, Upkeep: 3},
	EquitesCaesaris:    {Wood: 550, Clay: 640, Iron: 800, Crop: 180, BaseTime: 3520, Attack: 180, DefInfantry: 80, DefCavalry: 105, Speed: 10, Capacity: 70, Upkeep: 4},
	RomanRam:           {Wood: 900, Clay: 360, Iron: 500, Crop: 70, BaseTime: 4600, Attack: 60, DefInfantry: 30, DefCavalry: 75, Speed: 4, Capacity: 0, Upkeep: 3},
	FireCatapult:       {Wood: 950, Clay: 1350, Iron: 600, Crop: 90, BaseTime: 9000, Attack: 75, DefInfantry: 60, DefCavalry: 10, Speed: 3, Capacity: 0, Upkeep: 6},
	Senator:            {Wood: 30750, Clay: 27200, Iron: 45000, Crop: 37500, BaseTime: 90700, Attack: 50, DefInfantry: 40, DefCavalry: 30, Speed: 5, Capacity: 0, Upkeep: 5},
	RomanSettler:       {Wood: 5800, Clay: 5300, Iron: 7200, Crop: 5500, BaseTime: 26900, Attack: 0, DefInfantry: 80, DefCavalry: 80, Speed: 5, Capacity: 3000, Upkeep: 1},
	Clubswinger:        {Wood: 95, Clay: 75, Iron: 40, Crop: 40, BaseTime: 720, Attack: 40, DefInfantry: 20, DefCavalry: 5, Speed: 7, Capacity: 60, Upkeep: 1},
	Spearman:           {Wood: 145, Clay: 70, Iron: 85, Crop: 40, BaseTime: 1120, Attack: 10, DefInfantry: 35, DefCavalry: 60, Speed: 7, Capacity: 40, Upkeep: 1},
	Axeman:             {Wood: 130, Clay: 120, Iron: 170, Crop: 70, BaseTime: 1200, Attack: 60, DefInfantry: 30, DefCavalry: 30, Speed: 6, Capacity: 50, Upkeep: 1},
	Scout:              {Wood: 160, Clay: 100, Iron: 50, Crop: 50, BaseTime: 1120, Attack: 0, DefInfantry: 10, DefCavalry: 5, Speed: 9, Capacity: 0, Upkeep: 1},
	Paladin:            {Wood: 370, Clay: 270, Iron: 290, Crop: 75, BaseTime: 2400, Attack: 55, DefInfantry: 100, DefCavalry: 40, Speed: 10, Capacity: 110, Upkeep: 2},
	TeutonicKnight:     {Wood: 450, Clay: 515, Iron: 480, Crop: 80, BaseTime: 2960, Attack: 150, DefInfantry: 50, DefCavalry: 75, Speed: 9, Capacity: 80, Upkeep: 3},
	TeutonRam:          {Wood: 1000, Clay: 300, Iron: 350, Crop: 70, BaseTime: 4200, Attack: 65, DefInfantry: 30, DefCavalry: 80, Speed: 4, Capacity: 0, Upkeep: 3},
	TeutonCatapult:     {Wood: 900, Clay: 1200, Iron: 600, Crop: 60, BaseTime: 9000, Attack: 50, DefInfantry: 60, DefCavalry: 10, Speed: 3, Capacity: 0, Upkeep: 6},
	Chief:              {Wood: 35500, Clay: 26600, Iron: 25000, Crop: 27200, BaseTime: 70500, Attack: 40, DefInfantry: 60, DefCavalry: 40, Speed: 5, Capacity: 0, Upkeep: 4},
	TeutonSettler:      {Wood: 7200, Clay: 5500, Iron: 5800, Crop: 6500, BaseTime: 31000, Attack: 10, DefInfantry: 80, DefCavalry: 80, Speed: 5, Capacity: 3000, Upkeep: 1},
	Phalanx:            {Wood: 100, Clay: 130, Iron: 55, Crop: 30, BaseTime: 1040, Attack: 15, DefInfantry: 40, DefCavalry: 50, Speed: 7, Capacity: 35, Upkeep: 1},
	Swordsman:          {Wood: 140, Clay: 150, Iron: 185, Crop: 60, BaseTime: 1440, Attack: 65, DefInfantry: 35, DefCavalry: 20, Speed: 6, Capacity: 45, Upkeep: 1},
	Pathfinder:         {Wood: 170, Clay: 150, Iron: 20, Crop: 40, BaseTime: 1360, Attack: 0, DefInfantry: 20, DefCavalry: 10, Speed: 17, Capacity: 0, Upkeep: 2},
	TheutatesThunder:   {Wood: 350, Clay: 450, Iron: 230, Crop: 60, BaseTime: 2480, Attack: 90, DefInfantry: 25, DefCavalry: 40, Speed: 19, Capacity: 75, Upkeep: 2},
	Druidrider:         {Wood: 360, Clay: 330, Iron: 280, Crop: 120, BaseTime: 2560, Attack: 45, DefInfantry: 115, DefCavalry: 55, Speed: 16, Capacity: 35, Upkeep: 2},
	Haeduan:            {Wood: 500, Clay: 620, Iron: 675, Crop: 170, BaseTime: 3120, Attack: 140, DefInfantry: 50, DefCavalry: 165, Speed: 13, Capacity: 65, Upkeep: 3},
	GaulRam:            {Wood: 950, Clay: 555, Iron: 330, Crop: 75, BaseTime: 5000, Attack: 50, DefInfantry: 30, DefCavalry: 105, Speed: 4, Capacity: 0, Upkeep: 3},
	GaulCatapult:       {Wood: 960, Clay: 1450, Iron: 630, Crop: 90, BaseTime: 9000, Attack: 70, DefInfantry: 45, DefCavalry: 10, Speed: 3, Capacity: 0, Upkeep: 6},
	Chieftain:          {Wood: 30750, Clay: 45400, Iron: 31000, Crop: 37500, BaseTime: 90700, Attack: 40, DefInfantry: 50, DefCavalry: 50, Speed: 4, Capacity: 0, Upkeep: 4},
	GaulSettler:        {Wood: 5500, Clay: 7000, Iron: 5300, Crop: 4900, BaseTime: 22700, Attack: 0, DefInfantry: 80, DefCavalry: 80, Speed: 5, Capacity: 3000, Upkeep: 1},
	Rat:                {Wood: 85, Clay: 75, Iron: 120, Crop: 25, BaseTime: 1600, Attack: 10, DefInfantry: 25, DefCavalry: 20, Speed: 7, Capacity: 45, Upkeep: 1},
	Spider:             {Wood: 125, Clay: 130, Iron: 60, Crop: 40, BaseTime: 1800, Attack: 20, DefInfantry: 35, DefCavalry: 40, Speed: 7, Capacity: 65, Upkeep: 1},
	Snake:              {Wood: 140, Clay: 150, Iron: 40, Crop: 60, BaseTime: 1900, Attack: 60, DefInfantry: 40, DefCavalry: 60, Speed: 6, Capacity: 80, Upkeep: 1},
	Bat:                {Wood: 95, Clay: 120, Iron: 65, Crop: 25, BaseTime: 2000, Attack: 10, DefInfantry: 66, DefCavalry: 50, Speed: 9, Capacity: 0, Upkeep: 1},
	WildBoar:           {Wood: 250, Clay: 200, Iron: 125, Crop: 45, BaseTime: 2000, Attack: 50, DefInfantry: 70, DefCavalry: 33, Speed: 10, Capacity: 120, Upkeep: 2},
	Wolf:               {Wood: 250, Clay: 125, Iron: 250, Crop: 150, BaseTime: 2000, Attack: 100, DefInfantry: 80, DefCavalry: 70, Speed: 9, Capacity: 150, Upkeep: 2},
	Bear:               {Wood: 250, Clay: 220, Iron: 135, Crop: 50, BaseTime: 2000, Attack: 250, DefInfantry: 140, DefCavalry: 200, Speed: 4, Capacity: 125, Upkeep: 3},
	Crocodile:          {Wood: 125, Clay: 250, Iron: 300, Crop: 65, BaseTime: 2000, Attack: 450, DefInfantry: 380, DefCavalry: 240, Speed: 3, Capacity: 0, Upkeep: 3},
	Tiger:              {Wood: 350, Clay: 350, Iron: 125, Crop: 80, BaseTime: 70500, Attack: 200, DefInfantry: 170, DefCavalry: 250, Speed: 5, Capacity: 0, Upkeep: 3},
	Elephant:           {Wood: 350, Clay: 250, Iron: 135, Crop: 100, BaseTime: 31000, Attack: 600, DefInfantry: 440, DefCavalry: 520, Speed: 5, Capacity: 3000, Upkeep: 5},
}

// unitTrainingBuildings maps each trainable TroopType to its required building type(s).
// Expansion units (chiefs/settlers) may be trained in Residence or Palace.
// Ported from Technology.php trainUnit() and getTrainingList() barracks/stables/workshop/residence arrays.
var unitTrainingBuildings = map[TroopType][]BuildingType{
	// Roman infantry → Barracks
	Legionnaire: {Barracks},
	Praetorian:  {Barracks},
	Imperian:    {Barracks},
	// Roman cavalry → Stable
	EquitesLegati:      {Stable},
	EquitesImperatoris: {Stable},
	EquitesCaesaris:    {Stable},
	// Roman siege → Workshop
	RomanRam:     {Workshop},
	FireCatapult: {Workshop},
	// Roman expansion → Residence or Palace
	Senator:      {Residence, Palace},
	RomanSettler: {Residence, Palace},
	// Teuton infantry → Barracks (Scout u14 is infantry-categorised in PHP)
	Clubswinger: {Barracks},
	Spearman:    {Barracks},
	Axeman:      {Barracks},
	Scout:       {Barracks},
	// Teuton cavalry → Stable
	Paladin:        {Stable},
	TeutonicKnight: {Stable},
	// Teuton siege → Workshop
	TeutonRam:      {Workshop},
	TeutonCatapult: {Workshop},
	// Teuton expansion → Residence or Palace
	Chief:         {Residence, Palace},
	TeutonSettler: {Residence, Palace},
	// Gaul infantry → Barracks
	Phalanx:   {Barracks},
	Swordsman: {Barracks},
	// Gaul cavalry → Stable
	Pathfinder:       {Stable},
	TheutatesThunder: {Stable},
	Druidrider:       {Stable},
	Haeduan:          {Stable},
	// Gaul siege → Workshop
	GaulRam:      {Workshop},
	GaulCatapult: {Workshop},
	// Gaul expansion → Residence or Palace
	Chieftain:   {Residence, Palace},
	GaulSettler: {Residence, Palace},
}

// UnitCost returns the per-unit resource cost for training the given troop type.
func UnitCost(tt TroopType) (Resources, bool) {
	stats, ok := unitData[tt]
	if !ok {
		return Resources{}, false
	}
	return Resources{stats.Wood, stats.Clay, stats.Iron, stats.Crop}, true
}

// UnitTrainingBuildings returns the set of building types that can train the given troop.
// Expansion units return two valid building types (Residence and Palace).
func UnitTrainingBuildings(tt TroopType) ([]BuildingType, bool) {
	buildings, ok := unitTrainingBuildings[tt]
	return buildings, ok
}

// TrainingTimePerUnit calculates the training time (seconds) per unit at the given
// building type and level. Formula from Technology.php trainUnit():
//
//	each = round((bid[level]['attri'] / 100) * unit_base_time)
//
// where attri follows 100 * 0.9^(level-1) for all standard training buildings.
func TrainingTimePerUnit(tt TroopType, buildingLevel int) (int64, bool) {
	stats, ok := unitData[tt]
	if !ok || buildingLevel < 1 {
		return 0, false
	}
	attri := 100.0 * math.Pow(0.9, float64(buildingLevel-1))
	return int64(math.Round(attri / 100.0 * float64(stats.BaseTime))), true
}

// UnitStatsOf returns a unit's stats.
func UnitStatsOf(tt TroopType) (UnitStats, bool) {
	stats, ok := unitData[tt]
	return stats, ok
}

// IsCavalry reports whether the unit is mounted (Battle.php $calvary).
func IsCavalry(tt TroopType) bool {
	switch tt {
	case EquitesLegati, EquitesImperatoris, EquitesCaesaris, Paladin, TeutonicKnight, Pathfinder, TheutatesThunder, Druidrider, Haeduan:
		return true
	}
	return false
}

// IsRam and IsCatapult identify siege engines; IsScout the scouts.
func IsRam(tt TroopType) bool { return tt == RomanRam || tt == TeutonRam || tt == GaulRam }
func IsCatapult(tt TroopType) bool {
	return tt == FireCatapult || tt == TeutonCatapult || tt == GaulCatapult
}
func IsScout(tt TroopType) bool { return tt == EquitesLegati || tt == Scout || tt == Pathfinder }
func IsChief(tt TroopType) bool { return tt == Senator || tt == Chief || tt == Chieftain }
