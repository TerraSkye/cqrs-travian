package support

import (
	"math"
	"sort"
)

// Army is one side's troops in a battle with the smithy levels they were
// trained under: weapon levels for an attacker, armour levels for a
// defender (Battle.php $att_ab / $def_ab).
type Army struct {
	Troops        Troops
	WeaponLevels  map[TroopType]int
	ArmorLevels   map[TroopType]int
	FromVillageID string // for reinforcements: who sent them
}

// BattleInput is everything Battle::calculateBattle read at resolution.
type BattleInput struct {
	Attacker      Army
	AttackerTribe Tribe
	AttackerPop   int
	BreweryLevel  int // the attacker's Brewery (Teutons)

	Defenders       []Army // the village's own troops first, then each reinforcement
	DefenderTribe   Tribe
	DefenderPop     int
	WallLevel       int
	ResidenceLevel  int // Residence or Palace, the higher
	StonemasonLevel int

	// Raid fights with raid losses and leaves the rams and catapults idle
	// (Automation::sendunitsComplete only resolves siege for type 3).
	Raid bool
}

// BattleOutcome is what calculateBattle returned.
type BattleOutcome struct {
	AttackPoints  float64
	DefensePoints float64
	Morale        float64
	AttackerWon   bool

	AttackerLossRatio float64 // share of the attacker's troops that died
	DefenderLossRatio float64 // share of every defender's troops that died
	AttackerLosses    Troops
	DefenderLosses    []Troops // per defender, in input order
	Survivors         Troops   // the attacker's

	Bounty         int64 // what the survivors can carry
	WallLevelAfter int
	// CatapultDamage is what the surviving catapults do to the buildings
	// they are aimed at (Battle::calculateCatapultsDamage); the caller
	// applies it to each target with NewBuildingLevel, split over two
	// targets when there are two rows.
	CatapultDamage float64
}

// sigma is the siege efficiency curve (Battle.php $sigma).
func sigma(x float64) float64 {
	if x > 1 {
		return (2 - math.Pow(x, -1.5)) / 2
	}
	return math.Pow(x, 1.5) / 2
}

// upgraded is a unit's attack or defence value with a smithy level
// applied: value + (value + 300 × upkeep / 7) × (1.007^level − 1).
func upgraded(value, upkeep, level int) float64 {
	if level <= 0 {
		return float64(value)
	}
	v := float64(value) + (float64(value)+300*float64(upkeep)/7)*(math.Pow(1.007, float64(level))-1)
	return math.Round(v*10000) / 10000
}

// wallFactor is the wall's per-level defence factor by the defender's
// tribe: Romans 1.030, Teutons 1.020, Gauls 1.025.
func wallFactor(tribe Tribe) float64 {
	switch tribe {
	case Roman:
		return 1.030
	case Teutons:
		return 1.020
	}
	return 1.025
}

// Battle resolves an attack or raid as Battle::calculateBattle did (type 3
// normal, type 4 raid), without heroes or artifacts; Scouting resolves a
// scouting mission (type 1).
func Battle(in BattleInput) BattleOutcome {
	var out BattleOutcome
	var ap, cap, dp, cdp float64
	involve := 0
	rams, catapults := 0, 0

	// Attacker points, by infantry and cavalry.
	for tt, n := range in.Attacker.Troops {
		stats, ok := unitData[tt]
		if !ok || n <= 0 {
			continue
		}
		value := upgraded(stats.Attack, stats.Upkeep, in.Attacker.WeaponLevels[tt]) * float64(n)
		if IsCavalry(tt) {
			cap += value
		} else {
			ap += value
		}
		if IsRam(tt) {
			rams += int(n)
		}
		if IsCatapult(tt) {
			catapults += int(n)
		}
		involve += int(n)
	}

	// Defender points.
	for _, d := range in.Defenders {
		for tt, n := range d.Troops {
			stats, ok := unitData[tt]
			if !ok || n <= 0 {
				continue
			}
			dp += upgraded(stats.DefInfantry, stats.Upkeep, d.ArmorLevels[tt]) * float64(n)
			cdp += upgraded(stats.DefCavalry, stats.Upkeep, d.ArmorLevels[tt]) * float64(n)
			involve += int(n)
		}
	}

	// Wall and Residence.
	residence := 2*math.Pow(float64(in.ResidenceLevel), 2) + 10
	if in.WallLevel > 0 {
		wall := math.Round(math.Pow(wallFactor(in.DefenderTribe), float64(in.WallLevel))*1000) / 1000
		if dp > 0 || cdp > 0 {
			dp *= wall
			cdp *= wall
		} else {
			dp = 10 * wall * float64(in.WallLevel)
			cdp = 10 * wall * float64(in.WallLevel)
		}
		dp += residence * wall
		cdp += residence * wall
	} else {
		dp += residence
		cdp += residence
	}

	// Resulting points: the Brewery raises the attack; the defence is
	// adduced by the attacker's infantry/cavalry share.
	brewery, _ := BuildingAttribute(Brewery, in.BreweryLevel)
	rap := math.Round((ap + cap) + (ap+cap)/100*brewery)
	var rdp float64
	if rap == 0 {
		rdp = math.Round(dp + cdp)
	} else {
		rdp = math.Round(math.Round(cap/rap*10000)/10000*cdp + math.Round(ap/rap*10000)/10000*dp)
	}
	out.AttackPoints, out.DefensePoints = rap, rdp
	winner := rap > rdp

	// Morale.
	morale := 1.0
	if in.AttackerPop > in.DefenderPop {
		denom := rdp
		if denom <= 0 {
			denom = 1
		}
		morale = 1 / (math.Round(math.Max(0.667, math.Pow(float64(in.DefenderPop)/float64(in.AttackerPop), 0.2*math.Min(1, rap/denom)))*1000) / 1000)
	}
	out.Morale = morale

	// The battle-size exponent.
	m := 1.5
	if involve >= 1000 {
		m = 2 * math.Round((1.8592-math.Pow(float64(involve), 0.015))*10000) / 10000
	}
	m = math.Min(math.Max(m, 1.2578), 1.5)

	if rap == 0 {
		// Nothing attacked: the attacker loses nothing and takes nothing.
		out.AttackerLossRatio, out.DefenderLossRatio = 0, 0
		winner = false
	} else if in.Raid {
		var holder float64
		if winner {
			holder = math.Pow(rdp*morale/rap, m)
		} else {
			holder = math.Pow(rap/(rdp*morale), m)
		}
		holder = holder / (1 + holder)
		if winner {
			out.AttackerLossRatio, out.DefenderLossRatio = holder, 1-holder
		} else {
			out.AttackerLossRatio, out.DefenderLossRatio = 1-holder, holder
		}
	} else {
		if winner {
			out.AttackerLossRatio = math.Pow(rdp*morale/rap, m)
		} else {
			out.AttackerLossRatio = 1
		}
		if out.AttackerLossRatio >= 1 {
			out.AttackerLossRatio = 1
			winner = false
		}
		if !winner {
			out.DefenderLossRatio = math.Pow(rap/(rdp*morale), m)
		} else {
			out.DefenderLossRatio = 1
		}
		if out.DefenderLossRatio >= 1 {
			out.DefenderLossRatio = 1
			winner = true
		}
	}
	out.AttackerWon = winner

	// Casualties, rounded per unit type.
	out.AttackerLosses = make(Troops)
	out.Survivors = make(Troops)
	for tt, n := range in.Attacker.Troops {
		dead := int64(math.Round(out.AttackerLossRatio * float64(n)))
		if dead > 0 {
			out.AttackerLosses[tt] = dead
		}
		if n-dead > 0 {
			out.Survivors[tt] = n - dead
		}
	}
	for _, d := range in.Defenders {
		losses := make(Troops)
		for tt, n := range d.Troops {
			if dead := int64(math.Round(out.DefenderLossRatio * float64(n))); dead > 0 {
				losses[tt] = dead
			}
		}
		out.DefenderLosses = append(out.DefenderLosses, losses)
	}

	// Siege: surviving rams hit the wall, surviving catapults the target.
	ratio := rap
	if rdp > 0 {
		ratio = rap / rdp
	}
	durability := 1.0
	if d, ok := BuildingAttribute(StonemasonsLodge, in.StonemasonLevel); ok && d > 0 {
		durability = d / 100
	}
	out.WallLevelAfter = in.WallLevel
	if rams > 0 && in.WallLevel > 0 && !in.Raid {
		rams -= int(math.Round(float64(rams) * out.AttackerLossRatio))
		ramLevel := in.Attacker.WeaponLevels[ramOf(in.AttackerTribe)]
		upgrade := math.Round(200*math.Pow(1.0205, float64(ramLevel))) / 200
		damage := siegeDamage(rams, upgrade, durability, ratio, 1)
		out.WallLevelAfter = NewBuildingLevel(in.WallLevel, damage)
	}
	if catapults > 0 && !in.Raid {
		catapults -= int(math.Round(float64(catapults) * out.AttackerLossRatio))
		cataLevel := in.Attacker.WeaponLevels[catapultOf(in.AttackerTribe)]
		upgrade := math.Round(200*math.Pow(1.0205, float64(cataLevel))) / 200
		defPop := float64(in.DefenderPop)
		if defPop <= 0 {
			defPop = 1
		}
		cataMorale := math.Min(math.Max(math.Pow(float64(in.AttackerPop)/defPop, 0.3), 1), 3)
		out.CatapultDamage = siegeDamage(catapults, upgrade, durability, ratio, cataMorale)
	}

	// Bounty: what the survivors carry.
	for tt, n := range out.Survivors {
		out.Bounty += n * int64(unitData[tt].Capacity)
	}
	return out
}

func ramOf(tribe Tribe) TroopType {
	switch tribe {
	case Roman:
		return RomanRam
	case Teutons:
		return TeutonRam
	}
	return GaulRam
}

func catapultOf(tribe Tribe) TroopType {
	switch tribe {
	case Roman:
		return FireCatapult
	case Teutons:
		return TeutonCatapult
	}
	return GaulCatapult
}

// siegeDamage is Battle::calculateCatapultsDamage.
func siegeDamage(engines int, upgrade, durability, ratio, morale float64) float64 {
	efficiency := math.Floor(float64(engines) / durability)
	return 4 * sigma(ratio) * efficiency * upgrade / morale
}

// NewBuildingLevel is Battle::calculateNewBuildingLevel: the level a
// building at level is left at after damage.
func NewBuildingLevel(level int, damage float64) int {
	damage -= 0.5
	if damage < 0 {
		return level
	}
	for damage >= float64(level) && level > 0 {
		damage -= float64(level)
		level--
	}
	return level
}

// Loot splits what the attacker can carry over the resources the village
// has beyond its crannies, evenly, as Automation::sendunitsComplete did:
// each round takes the same amount of every resource that still has some,
// until the bounty or the resources run out.
func Loot(bounty int64, stock Resources, protected int64) Resources {
	var taken Resources
	available := stock
	for i := range available {
		available[i] = max(available[i]-protected, 0)
	}
	for round := 0; round < 8 && bounty > 0; round++ {
		var open []int
		for i, a := range available {
			if a > 0 {
				open = append(open, i)
			}
		}
		if len(open) == 0 {
			break
		}
		share := bounty / int64(len(open))
		if share == 0 {
			// Less than one per resource: take one each in a fixed order.
			sort.Ints(open)
			for _, i := range open {
				if bounty == 0 {
					break
				}
				available[i]--
				taken[i]++
				bounty--
			}
			break
		}
		for _, i := range open {
			take := min(share, available[i])
			available[i] -= take
			taken[i] += take
			bounty -= take
		}
	}
	return taken
}

// SlowestSpeed is the speed of the slowest unit in troops, in fields per
// hour; 0 for no troops.
func SlowestSpeed(troops Troops) int {
	slowest := 0
	for tt, n := range troops {
		if n <= 0 {
			continue
		}
		if s := unitData[tt].Speed; slowest == 0 || s < slowest {
			slowest = s
		}
	}
	return slowest
}

// TroopUpkeep is the crop troops eat per hour.
func TroopUpkeep(troops Troops) int64 {
	var upkeep int64
	for tt, n := range troops {
		upkeep += n * int64(unitData[tt].Upkeep)
	}
	return upkeep
}
