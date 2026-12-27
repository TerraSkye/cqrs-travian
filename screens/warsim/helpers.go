package warsim

import (
	"math"
	"net/url"
	"strconv"
	"strings"

	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
)

// Legacy tribe numbers (a1_v, a2_vN): 1 Romans, 2 Teutons, 3 Gauls, 4
// Nature.
const nature = 4

type pageData struct {
	WorldID  string
	Username string
	Village  *village_overview.Village

	Tribe   int   // the attacker's (a1_v), the player's by default
	Targets []int // the defenders' tribes ticked (a2_vN)
	Raid    bool  // ktyp 1
	Values  url.Values
	Result  *result
}

// result is what warsim.php shows above the forms (res_a<tribe>.tpl,
// res_d<tribe>.tpl and the siege lines).
type result struct {
	AttackerLoss float64 // the share of the attacker's troops that died
	DefenderLoss float64
	// The ram and catapult lines, when the attacker had them and there
	// was a wall or a target level (Battle::calculateBattle's result[7]
	// and [8], [3] and [4]).
	Rams, Catapults           bool
	WallBefore, WallAfter     int
	TargetBefore, TargetAfter int
}

// tribeOf is the legacy tribe number's tribe.
func tribeOf(n int) support.Tribe {
	switch n {
	case 1:
		return support.Roman
	case 2:
		return support.Teutons
	case 3:
		return support.Gual
	}
	return ""
}

func tribeNumber(t support.Tribe) int {
	switch t {
	case support.Teutons:
		return 2
	case support.Gual:
		return 3
	}
	return 1
}

func tribeName(n int) string {
	switch n {
	case 1:
		return "Romans"
	case 2:
		return "Teutons"
	case 3:
		return "Gauls"
	}
	return "Nature"
}

// unit is the tribe's i-th unit (1-10): the legacy unit numbers u1..u40
// are the port's troop types.
func unit(tribe, i int) support.TroopType {
	return support.TroopType((tribe-1)*10 + i)
}

// wall is the tribe's wall: its input, its sprite and its name
// (def_end.tpl).
type wall struct {
	Name, Class, Title string
}

func wallOf(tribe int) wall {
	switch tribe {
	case 1:
		return wall{"wall1", "uwall", "City Wall"}
	case 2:
		return wall{"wall2", "ubarr", "Earth Wall"}
	}
	return wall{"wall3", "ustock", "Palisade"}
}

func (d pageData) has(target int) bool {
	for _, t := range d.Targets {
		if t == target {
			return true
		}
	}
	return false
}

// value is the form's value as posted, the default when there is none.
func (d pageData) value(name, fallback string) string {
	if v := d.Values.Get(name); v != "" {
		return v
	}
	return fallback
}

// count is a posted number, at least 0 and at most limit (0: none).
func count(values url.Values, name string, limit int64) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(values.Get(name)), 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	if limit > 0 && n > limit {
		return limit
	}
	return n
}

// simulate is Battle::procSim and simulate: the attacker's units and
// Blacksmith levels against every ticked defender's units and Armoury
// levels, with the walls, Palace, Stonemason's Lodge and populations. The
// first ticked tribe is the defender's for the wall bonus, the last wall
// given is the wall (procSim's loop over wall1..wall5). When the rams
// bring the wall down the battle is fought again behind the lower wall,
// as procSim did.
func simulate(d pageData) *result {
	v := d.Values
	attacker := support.Army{Troops: make(support.Troops), WeaponLevels: make(map[support.TroopType]int)}
	sum := int64(0)
	for i := 1; i <= 10; i++ {
		tt := unit(d.Tribe, i)
		if n := count(v, "a1_"+strconv.Itoa(i), 0); n > 0 {
			attacker.Troops[tt] = n
			sum += n
		}
		if i <= 8 {
			attacker.WeaponLevels[tt] = int(count(v, "f1_"+strconv.Itoa(i), 20))
		}
	}
	if sum == 0 || len(d.Targets) == 0 {
		return nil
	}
	defender := support.Army{Troops: make(support.Troops), ArmorLevels: make(map[support.TroopType]int)}
	for _, target := range d.Targets {
		for i := 1; i <= 10; i++ {
			tt := unit(target, i)
			name := strconv.Itoa(int(tt))
			if n := count(v, "a2_"+name, 0); n > 0 {
				defender.Troops[tt] = n
			}
			defender.ArmorLevels[tt] = int(count(v, "f2_"+name, 20))
		}
	}
	wallLevel := 0
	for _, target := range d.Targets {
		if target != nature && v.Has(wallOf(target).Name) {
			wallLevel = int(count(v, wallOf(target).Name, 20))
		}
	}
	in := support.BattleInput{
		Attacker:        attacker,
		AttackerTribe:   tribeOf(d.Tribe),
		AttackerPop:     int(max(count(v, "ew1", 0), 1)),
		Defenders:       []support.Army{defender},
		DefenderTribe:   tribeOf(d.Targets[0]),
		DefenderPop:     int(max(count(v, "ew2", 0), 1)),
		WallLevel:       wallLevel,
		ResidenceLevel:  int(count(v, "palast", 20)),
		StonemasonLevel: int(count(v, "stonemason", 20)),
		Raid:            d.Raid,
	}
	out := support.Battle(in)
	r := &result{WallBefore: wallLevel, WallAfter: out.WallLevelAfter, TargetBefore: int(count(v, "kata", 0))}
	if out.WallLevelAfter != wallLevel {
		in.WallLevel = out.WallLevelAfter
		out = support.Battle(in)
	}
	r.AttackerLoss, r.DefenderLoss = out.AttackerLossRatio, out.DefenderLossRatio
	for tt, n := range attacker.Troops {
		switch {
		case support.IsRam(tt) && n > 0 && wallLevel > 0:
			r.Rams = true
		case support.IsCatapult(tt) && n > 0 && r.TargetBefore > 0:
			r.Catapults = true
		}
	}
	r.TargetAfter = support.NewBuildingLevel(r.TargetBefore, out.CatapultDamage)
	return r
}

// dead is how many of n died at loss: round(n × loss), as res_a/res_d.
func dead(n int64, loss float64) int64 {
	return int64(math.Round(float64(n) * loss))
}

func itoa(i int) string { return strconv.Itoa(i) }

func i64toa(i int64) string { return strconv.FormatInt(i, 10) }

// inputName is a unit's input: a1_<1-10> for the attacker, a2_<legacy
// unit number> for a defender.
func inputName(prefix string, tribe, i int) string {
	if prefix == "a1_" {
		return prefix + itoa(i)
	}
	return prefix + itoa(int(unit(tribe, i)))
}

// unitMaxLength is the inputs' maxlength in the legacy forms: 10 digits
// for the fighting units, 6 for chiefs, settlers and animals.
func unitMaxLength(tribe, i int) string {
	if tribe == nature || i > 8 {
		return "6"
	}
	return "10"
}
