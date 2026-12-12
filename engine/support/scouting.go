package support

import "math"

// ScoutOption is what a scouting party looks for (a2b.php "spy"):
// resources, or defences (wall, Residence or Palace, crannies). The
// defender's troops are seen either way.
type ScoutOption int

const (
	ScoutResources ScoutOption = 1
	ScoutDefences  ScoutOption = 2
)

// ScoutAttack and ScoutDefence are the points a scout fights with when
// scouting (Battle::calculateBattle type 1 and getDataDefScout): 35 against
// 20, raised by the smithy levels like any unit.
const (
	ScoutAttack  = 35
	ScoutDefence = 20
)

// ScoutInput is what Battle::calculateBattle read for a scouting mission
// (type 1).
type ScoutInput struct {
	Attacker      Army // the scouts sent, with the attacker's weapon levels
	AttackerTribe Tribe
	AttackerPop   int
	BreweryLevel  int

	Defenders     []Army // the village's own troops first, then each reinforcement; only their scouts defend
	DefenderTribe Tribe
	DefenderPop   int
	WallLevel     int
}

// ScoutOutcome is what the scouting mission came to.
type ScoutOutcome struct {
	AttackPoints  float64
	DefensePoints float64
	Morale        float64
	// Detected is whether the defender had scouts: only then does the
	// attacker lose any, and only then does the defender get a report.
	Detected  bool
	LossRatio float64 // share of the party that died
	Losses    Troops
	Survivors Troops
}

// Scouting resolves a scouting mission as Battle::calculateBattle type 1
// did: only the defender's scouts defend, the attacker loses
// min((defence × morale / attack)^1.5, 1) of the party when detected and
// nothing otherwise; the defender loses nothing.
func Scouting(in ScoutInput) ScoutOutcome {
	var out ScoutOutcome
	var ap, dp float64
	for tt, n := range in.Attacker.Troops {
		if n <= 0 || !IsScout(tt) {
			continue
		}
		ap += upgraded(ScoutAttack, unitData[tt].Upkeep, in.Attacker.WeaponLevels[tt]) * float64(n)
	}
	for _, d := range in.Defenders {
		for tt, n := range d.Troops {
			if n <= 0 || !IsScout(tt) {
				continue
			}
			dp += upgraded(ScoutDefence, unitData[tt].Upkeep, d.ArmorLevels[tt]) * float64(n)
			out.Detected = true
		}
	}
	if in.WallLevel > 0 {
		wall := math.Round(math.Pow(wallFactor(in.DefenderTribe), float64(in.WallLevel))*1000) / 1000
		if dp > 0 {
			dp *= wall
		} else {
			dp = 10 * wall * float64(in.WallLevel)
		}
		dp += 10
	}
	brewery, _ := BuildingAttribute(Brewery, in.BreweryLevel)
	rap := math.Round(ap + ap/100*brewery)
	rdp := math.Round(dp)
	out.AttackPoints, out.DefensePoints = rap, rdp

	morale := 1.0
	if in.AttackerPop > in.DefenderPop {
		denom := rdp
		if denom <= 0 {
			denom = 1
		}
		morale = 1 / (math.Round(math.Max(0.667, math.Pow(float64(in.DefenderPop)/float64(in.AttackerPop), 0.2*math.Min(1, rap/denom)))*1000) / 1000)
	}
	out.Morale = morale

	holder := 1.0
	if rap > 0 {
		holder = math.Min(math.Pow(rdp*morale/rap, 1.5), 1)
		if rdp > rap {
			holder = 1
		}
	} else if rdp == 0 {
		holder = 0
	}
	if out.Detected {
		out.LossRatio = holder
	}

	out.Losses = make(Troops)
	out.Survivors = make(Troops)
	for tt, n := range in.Attacker.Troops {
		if n <= 0 {
			continue
		}
		dead := int64(math.Round(out.LossRatio * float64(n)))
		if dead > 0 {
			out.Losses[tt] = dead
		}
		if n-dead > 0 {
			out.Survivors[tt] = n - dead
		}
	}
	return out
}

// ScoutOf is the tribe's scout: Equites Legati, Scout or Pathfinder.
func ScoutOf(tribe Tribe) TroopType {
	switch tribe {
	case Roman:
		return EquitesLegati
	case Teutons:
		return Scout
	case Gual:
		return Pathfinder
	}
	return 0
}

// ChiefOf is the tribe's chief: Senator, Chief or Chieftain.
func ChiefOf(tribe Tribe) TroopType {
	switch tribe {
	case Roman:
		return Senator
	case Teutons:
		return Chief
	case Gual:
		return Chieftain
	}
	return 0
}

// CrannyCapacity is what the crannies hide of each resource, doubled for
// Gauls (Automation::sendunitsComplete $def_bonus); the scout report shows
// it as "Total crannies capacity".
func CrannyCapacity(tribe Tribe, levels []int) int64 {
	var hidden float64
	for _, level := range levels {
		h, _ := BuildingAttribute(Cranny, level)
		hidden += h
	}
	if tribe == Gual {
		hidden *= 2
	}
	return int64(hidden)
}
