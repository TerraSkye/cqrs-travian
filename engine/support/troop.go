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
