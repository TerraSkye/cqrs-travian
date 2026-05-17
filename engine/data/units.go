package data

import (
	"cqrs-travian/engine/support"
	"math"
)

// UnitStats holds the training cost and base training time for a troop type.
// Ported from GameEngine/Data/unitdata.php u1-u30.
type UnitStats struct {
	Wood     int64
	Clay     int64
	Iron     int64
	Crop     int64
	BaseTime int // base training time in seconds at SPEED=1, building level 1
}

// unitData maps TroopType to training cost and base time.
// TroopType 1-10 = Roman, 11-20 = Teuton, 21-30 = Gaul.
// Nature (31-40) and Natar (41-46) troops are not player-trainable.
var unitData = map[support.TroopType]UnitStats{
	// Roman troops (u1-u10)
	support.Legionnaire:          {Wood: 120, Clay: 100, Iron: 150, Crop: 30, BaseTime: 1600},
	support.Praetorian:           {Wood: 100, Clay: 130, Iron: 160, Crop: 70, BaseTime: 1760},
	support.Imperian:             {Wood: 150, Clay: 160, Iron: 210, Crop: 80, BaseTime: 1920},
	support.EquitesLegati:        {Wood: 140, Clay: 160, Iron: 20, Crop: 40, BaseTime: 1360},
	support.EquitesImperatoris:   {Wood: 550, Clay: 440, Iron: 320, Crop: 100, BaseTime: 2640},
	support.EquitesCaesaris:      {Wood: 550, Clay: 640, Iron: 800, Crop: 180, BaseTime: 3520},
	support.RomanRam:             {Wood: 900, Clay: 360, Iron: 500, Crop: 70, BaseTime: 4600},
	support.FireCatapult:         {Wood: 950, Clay: 1350, Iron: 600, Crop: 90, BaseTime: 9000},
	support.Senator:              {Wood: 30750, Clay: 27200, Iron: 45000, Crop: 37500, BaseTime: 90700},
	support.RomanSettler:         {Wood: 5800, Clay: 5300, Iron: 7200, Crop: 5500, BaseTime: 26900},
	// Teuton troops (u11-u20)
	support.Clubswinger:          {Wood: 95, Clay: 75, Iron: 40, Crop: 40, BaseTime: 720},
	support.Spearman:             {Wood: 145, Clay: 70, Iron: 85, Crop: 40, BaseTime: 1120},
	support.Axeman:               {Wood: 130, Clay: 120, Iron: 170, Crop: 70, BaseTime: 1200},
	support.Scout:                {Wood: 160, Clay: 100, Iron: 50, Crop: 50, BaseTime: 1120},
	support.Paladin:              {Wood: 370, Clay: 270, Iron: 290, Crop: 75, BaseTime: 2400},
	support.TeutonicKnight:       {Wood: 450, Clay: 515, Iron: 480, Crop: 80, BaseTime: 2960},
	support.TeutonRam:            {Wood: 1000, Clay: 300, Iron: 350, Crop: 70, BaseTime: 4200},
	support.TeutonCatapult:       {Wood: 900, Clay: 1200, Iron: 600, Crop: 60, BaseTime: 9000},
	support.Chief:                {Wood: 35500, Clay: 26600, Iron: 25000, Crop: 27200, BaseTime: 70500},
	support.TeutonSettler:        {Wood: 7200, Clay: 5500, Iron: 5800, Crop: 6500, BaseTime: 31000},
	// Gaul troops (u21-u30)
	support.Phalanx:              {Wood: 100, Clay: 130, Iron: 55, Crop: 30, BaseTime: 1040},
	support.Swordsman:            {Wood: 140, Clay: 150, Iron: 185, Crop: 60, BaseTime: 1440},
	support.Pathfinder:           {Wood: 170, Clay: 150, Iron: 20, Crop: 40, BaseTime: 1360},
	support.TheutatesThunder:     {Wood: 350, Clay: 450, Iron: 230, Crop: 60, BaseTime: 2480},
	support.Druidrider:           {Wood: 360, Clay: 330, Iron: 280, Crop: 120, BaseTime: 2560},
	support.Haeduan:              {Wood: 500, Clay: 620, Iron: 675, Crop: 170, BaseTime: 3120},
	support.GaulRam:              {Wood: 950, Clay: 555, Iron: 330, Crop: 75, BaseTime: 5000},
	support.GaulCatapult:         {Wood: 960, Clay: 1450, Iron: 630, Crop: 90, BaseTime: 9000},
	support.Chieftain:            {Wood: 30750, Clay: 45400, Iron: 31000, Crop: 37500, BaseTime: 90700},
	support.GaulSettler:          {Wood: 5500, Clay: 7000, Iron: 5300, Crop: 4900, BaseTime: 22700},
}

// unitTrainingBuildings maps each trainable TroopType to its required building type(s).
// Expansion units (chiefs/settlers) may be trained in Residence or Palace.
// Ported from Technology.php trainUnit() and getTrainingList() barracks/stables/workshop/residence arrays.
var unitTrainingBuildings = map[support.TroopType][]support.BuildingType{
	// Roman infantry → Barracks
	support.Legionnaire:        {support.Barracks},
	support.Praetorian:         {support.Barracks},
	support.Imperian:           {support.Barracks},
	// Roman cavalry → Stable
	support.EquitesLegati:      {support.Stable},
	support.EquitesImperatoris: {support.Stable},
	support.EquitesCaesaris:    {support.Stable},
	// Roman siege → Workshop
	support.RomanRam:           {support.Workshop},
	support.FireCatapult:       {support.Workshop},
	// Roman expansion → Residence or Palace
	support.Senator:            {support.Residence, support.Palace},
	support.RomanSettler:       {support.Residence, support.Palace},
	// Teuton infantry → Barracks (Scout u14 is infantry-categorised in PHP)
	support.Clubswinger:        {support.Barracks},
	support.Spearman:           {support.Barracks},
	support.Axeman:             {support.Barracks},
	support.Scout:              {support.Barracks},
	// Teuton cavalry → Stable
	support.Paladin:            {support.Stable},
	support.TeutonicKnight:     {support.Stable},
	// Teuton siege → Workshop
	support.TeutonRam:          {support.Workshop},
	support.TeutonCatapult:     {support.Workshop},
	// Teuton expansion → Residence or Palace
	support.Chief:              {support.Residence, support.Palace},
	support.TeutonSettler:      {support.Residence, support.Palace},
	// Gaul infantry → Barracks
	support.Phalanx:            {support.Barracks},
	support.Swordsman:          {support.Barracks},
	// Gaul cavalry → Stable
	support.Pathfinder:         {support.Stable},
	support.TheutatesThunder:   {support.Stable},
	support.Druidrider:         {support.Stable},
	support.Haeduan:            {support.Stable},
	// Gaul siege → Workshop
	support.GaulRam:            {support.Workshop},
	support.GaulCatapult:       {support.Workshop},
	// Gaul expansion → Residence or Palace
	support.Chieftain:          {support.Residence, support.Palace},
	support.GaulSettler:        {support.Residence, support.Palace},
}

// UnitCost returns the per-unit resource cost for training the given troop type.
func UnitCost(tt support.TroopType) (support.Resources, bool) {
	stats, ok := unitData[tt]
	if !ok {
		return support.Resources{}, false
	}
	return support.Resources{stats.Wood, stats.Clay, stats.Iron, stats.Crop}, true
}

// UnitTrainingBuildings returns the set of building types that can train the given troop.
// Expansion units return two valid building types (Residence and Palace).
func UnitTrainingBuildings(tt support.TroopType) ([]support.BuildingType, bool) {
	buildings, ok := unitTrainingBuildings[tt]
	return buildings, ok
}

// TrainingTimePerUnit calculates the training time (seconds) per unit at the given
// building type and level. Formula from Technology.php trainUnit():
//
//	each = round((bid[level]['attri'] / 100) * unit_base_time)
//
// where attri follows 100 * 0.9^(level-1) for all standard training buildings.
func TrainingTimePerUnit(tt support.TroopType, buildingLevel int) (int64, bool) {
	stats, ok := unitData[tt]
	if !ok || buildingLevel < 1 {
		return 0, false
	}
	attri := 100.0 * math.Pow(0.9, float64(buildingLevel-1))
	return int64(math.Round(attri / 100.0 * float64(stats.BaseTime))), true
}
