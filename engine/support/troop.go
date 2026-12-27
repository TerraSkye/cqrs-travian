package support

type TroopType int

const (
	// Roman troops
	Legionnaire TroopType = iota + 1
	Praetorian
	Imperian
	EquitesLegati
	EquitesImperatoris
	EquitesCaesaris
	RomanRam
	FireCatapult
	Senator
	RomanSettler

	// Teuton troops
	Clubswinger
	Spearman
	Axeman
	Scout
	Paladin
	TeutonicKnight
	TeutonRam
	TeutonCatapult
	Chief
	TeutonSettler

	// Gaul troops
	Phalanx
	Swordsman
	Pathfinder
	TheutatesThunder
	Druidrider
	Haeduan
	GaulRam
	GaulCatapult
	Chieftain
	GaulSettler

	// Nature troops
	Rat
	Spider
	Snake
	Bat
	WildBoar
	Wolf
	Bear
	Crocodile
	Tiger
	Elephant

	// Natar troops
	NatarPikeman
	NatarThornedWarrior
	NatarImperatoris
	NatarCaesaris
	NatarAxerider
	NatarSettler
)

type Troops map[TroopType]int64

type MovementType string

const (
	MovementAttack    MovementType = "attack"
	MovementRaid      MovementType = "raid"
	MovementReinforce MovementType = "reinforce"
	MovementReturn    MovementType = "return"
	MovementSettle    MovementType = "settle"
	MovementAdventure MovementType = "adventure"
	MovementSpy       MovementType = "spy"
)

var troopNames = map[TroopType]string{
	Legionnaire: "Legionnaire", Praetorian: "Praetorian", Imperian: "Imperian", EquitesLegati: "Equites Legati",
	EquitesImperatoris: "Equites Imperatoris", EquitesCaesaris: "Equites Caesaris", RomanRam: "Battering Ram",
	FireCatapult: "Fire Catapult", Senator: "Senator", RomanSettler: "Settler",
	Clubswinger: "Clubswinger", Spearman: "Spearman", Axeman: "Axeman", Scout: "Scout", Paladin: "Paladin",
	TeutonicKnight: "Teutonic Knight", TeutonRam: "Ram", TeutonCatapult: "Catapult", Chief: "Chief", TeutonSettler: "Settler",
	Phalanx: "Phalanx", Swordsman: "Swordsman", Pathfinder: "Pathfinder", TheutatesThunder: "Theutates Thunder",
	Druidrider: "Druidrider", Haeduan: "Haeduan", GaulRam: "Ram", GaulCatapult: "Trebuchet", Chieftain: "Chieftain", GaulSettler: "Settler",
	Rat: "Rat", Spider: "Spider", Snake: "Snake", Bat: "Bat", WildBoar: "Wild Boar", Wolf: "Wolf", Bear: "Bear",
	Crocodile: "Crocodile", Tiger: "Tiger", Elephant: "Elephant",
}

// Name is the unit's display name, as the original client showed it (U1 …
// U40). Units without a name yet have an empty one.
func (t TroopType) Name() string { return troopNames[t] }

// troopUpkeep is the crop a unit eats per hour, ported from unitdata.php 'pop'.
var troopUpkeep = map[TroopType]int{
	Legionnaire: 1, Praetorian: 1, Imperian: 1, EquitesLegati: 2, EquitesImperatoris: 3, EquitesCaesaris: 4,
	RomanRam: 3, FireCatapult: 6, Senator: 5, RomanSettler: 1,
	Clubswinger: 1, Spearman: 1, Axeman: 1, Scout: 1, Paladin: 2, TeutonicKnight: 3,
	TeutonRam: 3, TeutonCatapult: 6, Chief: 4, TeutonSettler: 1,
	Phalanx: 1, Swordsman: 1, Pathfinder: 2, TheutatesThunder: 2, Druidrider: 2, Haeduan: 3,
	GaulRam: 3, GaulCatapult: 6, Chieftain: 4, GaulSettler: 1,
}

// Upkeep is the crop a unit eats per hour.
func (t TroopType) Upkeep() int { return troopUpkeep[t] }

// TribeOf is the tribe that trains t: types 1-10 Roman, 11-20 Teuton,
// 21-30 Gaul; "" for nature and Natar units.
func TribeOf(t TroopType) Tribe {
	switch {
	case t >= Legionnaire && t <= RomanSettler:
		return Roman
	case t >= Clubswinger && t <= TeutonSettler:
		return Teutons
	case t >= Phalanx && t <= GaulSettler:
		return Gual
	}
	return ""
}

// IsNature reports whether t is one of the animals that hold the oases
// (unitdata.php u31-u40, the "nature" tribe 4).
func IsNature(t TroopType) bool { return t >= Rat && t <= Elephant }

// IsBasicUnit reports whether t is its tribe's first unit, which needs no
// research (Legionnaire, Clubswinger, Phalanx).
func IsBasicUnit(t TroopType) bool { return TribeOf(t) != "" && int(t)%10 == 1 }

// SettlerOf is the tribe's settler, the unit that founds villages.
func SettlerOf(tribe Tribe) TroopType {
	switch tribe {
	case Roman:
		return RomanSettler
	case Teutons:
		return TeutonSettler
	case Gual:
		return GaulSettler
	}
	return 0
}

// SettlersPerVillage is how many settlers found a village.
const SettlersPerVillage = 3

// SettlerSpeed is how many fields a settler travels per hour (unitdata.php
// 'speed' of u10, u20 and u30).
const SettlerSpeed = 5

// ExpansionSlots is how many villages a Residence or Palace at level may
// found: a Residence one at level 10 and two at 20, a Palace one at 10,
// two at 15 and three at 20.
func ExpansionSlots(buildingType BuildingType, level int) int {
	switch buildingType {
	case Residence:
		switch {
		case level >= 20:
			return 2
		case level >= 10:
			return 1
		}
	case Palace:
		switch {
		case level >= 20:
			return 3
		case level >= 15:
			return 2
		case level >= 10:
			return 1
		}
	}
	return 0
}

// CallBackSeconds is how long after sending a party can still be called
// back (16_walking.tpl, build.php: starttime + 90).
const CallBackSeconds = 90

// CanCallBack reports whether a party sent at tick departure, arriving at
// arrival, can still be called back at tick now: real seconds, whatever
// the server speed, and never once it is due.
func CanCallBack(departure, arrival, now int64) bool {
	return now-departure < CallBackSeconds/SecondsPerTick && now < arrival
}
