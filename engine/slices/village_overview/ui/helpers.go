package ui

import (
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"strconv"
	"strings"
)

// levelClass is the sprite class of a resource field's level marker:
// "level3", or "level3_active" while the field is being upgraded.
func levelClass(level int, upgrading bool) string {
	class := "level" + strconv.Itoa(level)
	if upgrading {
		class += "_active"
	}
	return class
}

// centreClass is the village centre's background: "d2_0" without a wall,
// with one the tribe's wall as dorf2.tpl chose it: "d2_11" for the City
// Wall, "d2_12" for the Earth Wall, "d2_1" for the Palisade.
func centreClass(v *village_overview.Village) string {
	switch v.Slots[support.WallSlot].Type {
	case support.CityWall:
		return "d2_11"
	case support.EarthWall:
		return "d2_12"
	case support.Palisade:
		return "d2_1"
	}
	return "d2_0"
}

func ticksLeft(v *village_overview.Village, job village_overview.QueueItem) int64 {
	if left := job.EndTick - v.CurrentTick; left > 0 {
		return left
	}
	return 0
}

// formatDuration renders seconds as the client did: h:mm:ss.
func formatDuration(seconds int) string {
	h, m, s := seconds/3600, seconds%3600/60, seconds%60
	return strconv.Itoa(h) + ":" + pad(m) + ":" + pad(s)
}

func pad(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// upgrade is what the build page shows below the costs: an upgrade action
// to Level, or a reason why none is possible.
type upgrade struct {
	Level   int
	Cost    support.Resources
	Pop     int
	Seconds int
	Reason  string // empty when the upgrade can be queued
}

// upgradeOf works out the next upgrade of slot, as Building::canBuild did.
func upgradeOf(v *village_overview.Village, slot int) (upgrade, bool) {
	s := v.Slots[slot]
	if s.Type == 0 {
		return upgrade{}, false
	}
	// While a job for the slot is in the queue the page shows the level
	// after that one, as upgrade.tpl did ($loopsame).
	from := s.Level
	if s.Upgrading {
		from++
	}
	if from >= support.MaxLevel(s.Type) {
		if s.Upgrading {
			return upgrade{Level: from, Reason: "Building max level under construction"}, true
		}
		return upgrade{Level: s.Level, Reason: "Building already at max level"}, true
	}
	cost, _, ok := support.BuildingCost(s.Type, from)
	if !ok {
		return upgrade{Level: s.Level, Reason: "Building already at max level"}, true
	}
	// The time shown is the time scheduled: the Main Building's pace,
	// rounded up to whole ticks.
	seconds, _ := support.BuildDuration(s.Type, from, v.TypeLevel(support.MainBuilding))
	u := upgrade{
		Level:   from + 1,
		Cost:    cost,
		Pop:     support.Population(s.Type, from+1) - support.Population(s.Type, from),
		Seconds: support.SecondsOf(support.TicksFor(seconds, v.Speed)),
	}
	switch {
	case s.Upgrading || v.QueueFull(slot):
		u.Reason = "The workers are already at work."
	case !v.CanAfford(cost):
		u.Reason = resourceReason(v, cost)
	}
	return u, true
}

// optionStatus is what the list of a new building shows under its costs:
// the construction action, the reason the workers cannot start, or the
// missing requirements.
func optionStatus(v *village_overview.Village, slot int, o village_overview.BuildOption) string {
	switch {
	case len(o.Missing) > 0:
		return "Requires: " + strings.Join(o.Missing, ", ")
	case v.QueueFull(slot):
		return "The workers are already at work."
	case !v.CanAfford(o.Cost):
		return resourceReason(v, o.Cost)
	}
	return ""
}

// resourceReason says why cost cannot be paid, as upgrade.tpl did: the
// storage is too small, the crop production is negative, or when the
// stock will cover it at the current production (calculateAvaliable).
func resourceReason(v *village_overview.Village, cost support.Resources) string {
	capacity := v.Capacity()
	for i := 0; i < 3; i++ {
		if cost[i] > capacity[i] {
			return "Upgrade the Warehouse first."
		}
	}
	if cost[3] > capacity[3] {
		return "Upgrade the Granary first."
	}
	rate := v.Production()
	seconds := 0
	for i := range cost {
		deficit := cost[i] - v.Resources[i]
		if deficit <= 0 {
			continue
		}
		if rate[i] <= 0 {
			if i == 3 {
				return "Your crop production is negative, you will never have enough resources."
			}
			return "Not enough resources"
		}
		need := int((deficit*3600 + rate[i] - 1) / rate[i])
		if need > seconds {
			seconds = need
		}
	}
	return "Enough resources in " + formatDuration(seconds) + " at " + doneAt(seconds)
}

// withResourceTime replaces a read model's plain "Not enough resources"
// with the timing resourceReason gives.
func withResourceTime(v *village_overview.Village, cost support.Resources, reason string) string {
	if reason == "Not enough resources" {
		return resourceReason(v, cost)
	}
	return reason
}

func demolitionTicksLeft(v *village_overview.Village) int64 {
	if v.Demolition == nil {
		return 0
	}
	if left := v.Demolition.EndTick - v.CurrentTick; left > 0 {
		return left
	}
	return 0
}

// storageUnits names what a storage building holds.
func storageUnits(buildingType support.BuildingType) string {
	if buildingType == support.Granary || buildingType == support.GreatGranary {
		return "crop units"
	}
	return "resource units"
}

func batchTicksLeft(v *village_overview.Village, b village_overview.TrainingBatch) int64 {
	if left := b.EndTick - v.CurrentTick; left > 0 {
		return left
	}
	return 0
}

func ticksUntil(v *village_overview.Village, endTick int64) int64 {
	if left := endTick - v.CurrentTick; left > 0 {
		return left
	}
	return 0
}

// attributeLabel names a building's attribute and its unit, as the
// original build pages did.
func attributeLabel(buildingType support.BuildingType) (label, unit string, ok bool) {
	switch buildingType {
	case support.Sawmill:
		return "lumber bonus", "percent", true
	case support.Brickyard:
		return "clay bonus", "percent", true
	case support.IronFoundry:
		return "iron bonus", "percent", true
	case support.GrainMill, support.Bakery:
		return "crop bonus", "percent", true
	case support.TournamentSquare:
		return "speed bonus", "percent", true
	case support.Cranny:
		return "hidden units", "units", true
	case support.CityWall, support.EarthWall, support.Palisade:
		return "defence bonus", "percent", true
	case support.StonemasonsLodge:
		return "durability", "percent", true
	case support.Brewery:
		return "attack bonus", "percent", true
	case support.Trapper:
		return "traps", "traps", true
	case support.GreatWorkshop:
		return "training time", "percent", true
	case support.TradeOffice:
		return "merchant capacity", "percent", true
	}
	return "", "", false
}

func fmtAttr(v float64) string {
	if v == float64(int64(v)) {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// Culture is what the Residence page shows of the player's culture points:
// the total earned, what all villages earn per day, and how many villages
// the player owns.
type Culture struct {
	Total    int64
	PerDay   int64
	Villages int
}

func celebrationName(t support.CelebrationType) string {
	if t == support.GreatCelebration {
		return "Great celebration"
	}
	return "Small celebration"
}

// resourceList writes resources as "100 | 200 | 0 | 50".
func resourceList(r support.Resources) string {
	return strconv.FormatInt(r[0], 10) + " | " + strconv.FormatInt(r[1], 10) + " | " + strconv.FormatInt(r[2], 10) + " | " + strconv.FormatInt(r[3], 10)
}

// nextArrival counts the shipments and finds the next tick one is due:
// the arrival, or for outgoing trades whose merchants are coming back,
// the return.
func nextArrival(v *village_overview.Village, shipments []village_overview.Shipment, outgoing bool) (count int, next int64) {
	for _, sh := range shipments {
		due := sh.ArrivalTick
		if outgoing && sh.Delivered {
			due = sh.ReturnTick
		}
		if next == 0 || due < next {
			next = due
		}
		count++
	}
	return count, next
}

// tribeUnits lists a tribe's ten units in order.
func tribeUnits(tribe support.Tribe) []support.TroopType {
	var units []support.TroopType
	for t := support.Legionnaire; t <= support.GaulSettler; t++ {
		if support.TribeOf(t) == tribe {
			units = append(units, t)
		}
	}
	return units
}

// sortedTroops lists the unit types present, in enum order.
func sortedTroops(troops support.Troops) []support.TroopType {
	var out []support.TroopType
	for t := support.Legionnaire; t <= support.Elephant; t++ {
		if troops[t] > 0 {
			out = append(out, t)
		}
	}
	return out
}

// troopList writes troops as "10 Legionnaire, 2 Equites Legati".
func troopList(troops support.Troops) string {
	var parts []string
	for _, t := range sortedTroops(troops) {
		parts = append(parts, strconv.FormatInt(troops[t], 10)+" "+t.Name())
	}
	return strings.Join(parts, ", ")
}

func movementName(mt support.MovementType) string {
	switch mt {
	case support.MovementAttack:
		return "Attack"
	case support.MovementRaid:
		return "Raid"
	case support.MovementReinforce:
		return "Reinforcement"
	}
	return string(mt)
}
