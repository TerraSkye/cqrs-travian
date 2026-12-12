package support

import (
	"math"
	"sort"
)

// StartingLoyalty is every village's loyalty when founded, and the most
// it regenerates to.
const StartingLoyalty = 100

// ChiefOutcome is what the chiefs of an attack achieved, as the report
// tells it (Automation::sendunitsComplete $info_chief).
type ChiefOutcome string

const (
	ChiefNone              ChiefOutcome = ""
	ChiefRaid              ChiefOutcome = "raid"              // "Could not reduce cultural points during raid"
	ChiefNoCulturePoints   ChiefOutcome = "no_culture_points" // "Not enough culture points."
	ChiefCannotTakeOver    ChiefOutcome = "cannot_take_over"  // "You cant take over this village." (last village, capital, no expansion slot)
	ChiefResidenceStanding ChiefOutcome = "residence"         // "The Palace/Residence isn't destroyed!"
	ChiefLoyaltyLowered    ChiefOutcome = "lowered"           // "The loyalty was lowered from X to Y."
	ChiefConquered         ChiefOutcome = "conquered"         // "Inhabitants of ... decided to join your empire."
)

// ChiefLoyaltyRange is the range (inclusive) a chief's roll comes from:
// Romans 20-30, Teutons and Gauls 20-25 (Automation::sendunitsComplete).
// The roll is side-loaded into the command and persisted in the event.
func ChiefLoyaltyRange(tribe Tribe) (min, max int) {
	if tribe == Roman {
		return 20, 30
	}
	return 20, 25
}

// LoyaltyReduction is what the surviving chiefs take off the loyalty, one
// roll each (Automation::sendunitsComplete): +5 with a great celebration in
// the attacker's village, −5 with one in the target, divided by the
// attacker's morale bonus, halved when a Teuton attacks with a Brewery.
func LoyaltyReduction(rolls []int, attackerCelebrating, defenderCelebrating bool, morale float64, brewery bool) float64 {
	if morale <= 0 {
		morale = 1
	}
	var total float64
	for _, roll := range rolls {
		r := float64(roll)
		if attackerCelebrating {
			r += 5
		}
		if defenderCelebrating {
			r -= 5
		}
		r /= morale
		if brewery {
			r /= 2
		}
		total += r
	}
	return total
}

// LoyaltyRegenerated is the loyalty after ticks at the world's speed with a
// Residence or Palace at level: one point per level per hour, up to 100
// (Automation::loyaltyRegeneration); nothing without one.
func LoyaltyRegenerated(loyalty float64, level int, ticks int64, speed int) float64 {
	if level <= 0 || ticks <= 0 {
		return math.Min(loyalty, StartingLoyalty)
	}
	hours := float64(ticks) * float64(max(speed, 1)) / SecondsPerHour
	return math.Min(StartingLoyalty, loyalty+float64(level)*hours)
}

// ConquestSlots is how many villages a chief attack from a village with
// the Residence or Palace at level may take over (Automation
// $canconquer): the expansion slots, as for settlers.
func ConquestSlots(buildingType BuildingType, level int) int {
	return ExpansionSlots(buildingType, level)
}

// IsTribeBuilding reports whether buildingType only its tribe can build:
// the Brewery, the Trapper and the Horse Drinking Trough, which a conquest
// by a larger player removes outright.
func IsTribeBuilding(buildingType BuildingType) bool {
	return buildingType == Brewery || buildingType == Trapper || buildingType == HorseDrinkingTrough
}

// ConquestLevels is the level every building of a conquered village is
// left at (Automation::sendunitsComplete): when the attacker's population
// exceeds the defender's, each one a level lower and the tribe buildings
// gone; the wall is destroyed in any case. Only the slots that change are
// returned, in slot order.
func ConquestLevels(types map[int]BuildingType, levels map[int]int, strongerAttacker bool) []SlotLevel {
	var out []SlotLevel
	for slot, level := range levels {
		if level <= 0 {
			continue
		}
		t := types[slot]
		switch {
		case slot == WallSlot || IsWall(t):
			out = append(out, SlotLevel{Slot: slot, Type: t, From: level, To: 0})
		case !strongerAttacker:
		case IsTribeBuilding(t):
			out = append(out, SlotLevel{Slot: slot, Type: t, From: level, To: 0})
		default:
			out = append(out, SlotLevel{Slot: slot, Type: t, From: level, To: level - 1})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Slot < out[j].Slot })
	return out
}

// SlotLevel is a building's level before and after a change.
type SlotLevel struct {
	Slot int
	Type BuildingType
	From int
	To   int
}
