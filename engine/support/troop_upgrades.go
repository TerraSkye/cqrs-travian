package support

// troopUpgradeLevel is one row of a per-unit weapon/armor upgrade cost table.
type troopUpgradeLevel struct {
	Cost     Resources
	TimeSecs int
}

// MaxTroopUpgradeLevel is the highest weapon/armor level a troop type can
// reach (verified T3.6: levels 0-20).
const MaxTroopUpgradeLevel = 20

// TroopUpgradeCost returns the resource cost and duration (in seconds) to
// upgrade troopType's weapon or armor from currentLevel to currentLevel+1.
// Returns false if troopType has no upgrade table (expansion units — Chief,
// Settler — cannot be upgraded) or currentLevel is out of range.
//
// Ported from GameEngine/Data/resdata.php ($ab1..$ab48). The legacy source
// uses this SAME per-unit table for both the Blacksmith (weapon) and
// Armoury (armor) upgrade of a given troop type.
func TroopUpgradeCost(troopType TroopType, currentLevel int) (Resources, int, bool) {
	levels, ok := troopUpgradeCost[troopType]
	if !ok {
		return Resources{}, 0, false
	}
	idx := currentLevel + 1
	if idx <= 0 || idx >= len(levels) {
		return Resources{}, 0, false
	}
	lv := levels[idx]
	return lv.Cost, lv.TimeSecs, true
}
