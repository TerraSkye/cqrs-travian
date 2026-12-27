package ui

import (
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"sort"
	"strconv"
	"strings"
	"time"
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
	// dorf2.tpl draws the wall of the player's tribe once there is one or
	// one is being built: Roman d2_11, Teuton d2_12, Gaul d2_1.
	if v.Slots[support.WallSlot].Type == 0 && !v.Upgrading(support.WallSlot) {
		return "d2_0"
	}
	switch v.Tribe {
	case support.Roman:
		return "d2_11"
	case support.Teutons:
		return "d2_12"
	}
	return "d2_1"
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
	Waiting bool   // it would wait in the Plus waiting loop (upgrade.tpl's code 9)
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
	for _, job := range v.Queue {
		if job.Slot == slot {
			from++
		}
	}
	if from >= support.MaxLevel(s.Type) {
		if v.Upgrading(slot) {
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
	// Building::canBuild's order: more jobs than the workers take, then
	// the food, the resources, then the workers on this kind of slot,
	// which a resource field words as a "waiting loop" (code 3) and a
	// building does not (code 2).
	switch {
	case len(v.Queue) > maxJobs(v):
		u.Reason = "The workers are already at work."
	case !v.FeedsBuilding(s.Type, from+1):
		u.Reason = notEnoughFood
	case !v.CanAfford(cost):
		u.Reason = resourceReason(v, cost)
	case v.QueueFull(slot) && v.CanWait(slot):
		u.Waiting = true
	case (v.Upgrading(slot) || v.QueueFull(slot)) && slot <= village_overview.ResourceFieldSlots:
		u.Reason = "The workers are already at work. (waiting loop)"
	case v.Upgrading(slot) || v.QueueFull(slot):
		u.Reason = "The workers are already at work."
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
	case !v.FeedsBuilding(o.Type, 1):
		return notEnoughFood
	case len(v.Queue) > maxJobs(v), v.QueueFull(slot) && !v.CanWait(slot):
		return "The workers are already at work."
	case !v.CanAfford(o.Cost):
		return resourceReason(v, o.Cost)
	}
	return ""
}

// maxJobs is Building's maxConcurrent: one job, a second for Romans (one
// per track), one more in the waiting loop with Plus. The page calls the
// workers busy only above it (canBuild tests allocated <= maxConcurrent).
func maxJobs(v *village_overview.Village) int {
	n := 1
	if v.Tribe == support.Roman {
		n++
	}
	if v.Plus {
		n++
	}
	return n
}

// notEnoughFood is the refusal when the crop would not feed the building's
// people (ENOUGH_FOOD_EXPAND_CROPLAND).
const notEnoughFood = "Not enough food. Expand cropland."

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
		return "Crop units"
	}
	return "Resource units"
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

// attributeLabels are a building's attribute rows as its
// Templates/Build/<gid>.tpl labelled them (the language file's CURRENT_* and
// *_LEVEL texts): the label of the current value, the one of the value at
// the next level (followed by the level), and the unit.
type attributeLabels struct{ Now, AtLevel, Unit string }

func attributeLabel(buildingType support.BuildingType) (attributeLabels, bool) {
	switch buildingType {
	case support.Sawmill:
		return attributeLabels{"Current wood bonus:", "Wood bonus at level", "Percent"}, true
	case support.Brickyard:
		return attributeLabels{"Current clay bonus:", "Clay bonus at level", "Percent"}, true
	case support.IronFoundry:
		return attributeLabels{"Current iron bonus:", "Iron bonus at level", "Percent"}, true
	case support.GrainMill, support.Bakery:
		return attributeLabels{"Current crop bonus:", "Crop bonus at level", "Percent"}, true
	case support.TournamentSquare:
		return attributeLabels{"Current speed bonus:", "Speed bonus at level", "Percent"}, true
	case support.Cranny:
		return attributeLabels{"Currently hidden units per resource:", "Hidden units per resource at level", "units"}, true
	case support.CityWall, support.EarthWall, support.Palisade:
		return attributeLabels{"Defence Bonus now:", "Defence Bonus at level", "Percent"}, true
	case support.StonemasonsLodge:
		return attributeLabels{"Current stability bonus:", "Stability bonus at level", "Percent"}, true
	case support.Brewery:
		return attributeLabels{"Current bonus:", "Bonus at level", "Percent"}, true
	case support.Trapper:
		return attributeLabels{"Current maximum traps to train:", "Maximum traps to train at level", "Traps"}, true
	case support.GreatWorkshop:
		return attributeLabels{"Current training time:", "Training time at level", "Percent"}, true
	case support.TradeOffice:
		return attributeLabels{"Current merchant load:", "Merchant load at level", "Percent"}, true
	}
	return attributeLabels{}, false
}

func fmtAttr(v float64) string {
	if v == float64(int64(v)) {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', 2, 64)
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

// movementRow is one line of the dorf1 movements box: the legacy icon and
// colour classes, the count of movements and the earliest arrival.
type movementRow struct {
	Icon  string // image class: def1, att1, att2, def2
	Class string // text class: d1 arriving, a1 on the way
	Title string
	Label string
	Count int
	Next  int64
}

// troopMovementRows groups the village's troop movements as movement.tpl
// did: reinforcements and own troops arriving, attacks on the village,
// then own attacks and own reinforcements on their way.
func troopMovementRows(v *village_overview.Village) []movementRow {
	rows := []movementRow{
		{Icon: "def1", Class: "d1", Title: "Arriving reinforcing troops", Label: "Reinf."},
		{Icon: "att1", Class: "a1", Title: "The village is under attack", Label: "Attack"},
		{Icon: "att2", Class: "a1", Title: "Own attacking troops", Label: "Attack"},
		{Icon: "def2", Class: "a1", Title: "Own reinforcing troops", Label: "Reinf."},
	}
	add := func(i int, tick int64) {
		rows[i].Count++
		if rows[i].Next == 0 || tick < rows[i].Next {
			rows[i].Next = tick
		}
	}
	for _, m := range v.TroopsIncoming {
		if m.MovementType == support.MovementReinforce {
			add(0, m.ArrivalTick)
		} else {
			add(1, m.ArrivalTick)
		}
	}
	for _, m := range v.TroopsOut {
		switch {
		case m.Returning:
			add(0, m.ArrivalTick)
		case m.MovementType == support.MovementReinforce:
			add(3, m.ArrivalTick)
		default:
			add(2, m.ArrivalTick)
		}
	}
	var shown []movementRow
	for _, r := range rows {
		if r.Count > 0 {
			shown = append(shown, r)
		}
	}
	return shown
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
	case support.MovementSpy:
		return "Scouting"
	}
	return string(mt)
}

// settlerParties counts the settler parties on their way out, or
// returning, and the next tick one arrives.
func settlerParties(v *village_overview.Village, returning bool) (count int, next int64) {
	for _, party := range v.Settlers {
		if party.Returning != returning {
			continue
		}
		count++
		if next == 0 || party.ArrivalTick < next {
			next = party.ArrivalTick
		}
	}
	return count, next
}

// splitTargets groups catapult targets as attack.tpl did: the resource
// fields and their processing buildings, then the other buildings.
func splitTargets(targets []support.BuildingType) (fields, buildings []support.BuildingType) {
	for _, t := range targets {
		switch t {
		case support.Woodcutter, support.ClayPit, support.IronMine, support.Cropland,
			support.Sawmill, support.Brickyard, support.IronFoundry, support.GrainMill, support.Bakery:
			fields = append(fields, t)
		default:
			buildings = append(buildings, t)
		}
	}
	return fields, buildings
}

// karteLink is the map tile page of a tile (karte.php?d=<id>&c=).
func karteLink(worldPath string, tileID int) string {
	return worldPath + "/karte?d=" + strconv.Itoa(tileID) + "&c=a0"
}

// tribeOr is tribe, or fallback when the read model does not know it.
func tribeOr(tribe, fallback support.Tribe) support.Tribe {
	if tribe == "" {
		return fallback
	}
	return tribe
}

// clockAt is the wall-clock time seconds from now, with seconds, as the
// Rally Point's "at 18:31:07".
func clockAt(seconds int) string {
	return time.Now().Add(time.Duration(seconds) * time.Second).Format("15:04:05")
}

// incomingParties lists what the Rally Point counts as incoming
// (16.tpl:17-30, getMovement 34): the parties on their way here but the
// scouts (16.tpl:26), and the village's own parties on their way back,
// by arrival.
func incomingParties(v *village_overview.Village) []village_overview.TroopMovement {
	var list []village_overview.TroopMovement
	for _, m := range v.TroopsIncoming {
		if m.MovementType != support.MovementSpy {
			list = append(list, m)
		}
	}
	for _, m := range v.TroopsOut {
		if m.Returning {
			list = append(list, m)
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].ArrivalTick < list[j].ArrivalTick })
	return list
}

// walkingParties lists the village's parties still on their way out
// (16_walking.tpl), by arrival.
func walkingParties(v *village_overview.Village) []village_overview.TroopMovement {
	var list []village_overview.TroopMovement
	for _, m := range v.TroopsOut {
		if !m.Returning {
			list = append(list, m)
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].ArrivalTick < list[j].ArrivalTick })
	return list
}

// movementLabel is the heading of a party's table: "Reinforcement for
// X", "Attack on X", "Raid on X", "Scouting X", or "Return from X".
func movementLabel(m village_overview.TroopMovement) string {
	if m.Returning {
		return "Return from " + m.ToName
	}
	switch m.MovementType {
	case support.MovementReinforce:
		return "Reinforcement for " + m.ToName
	case support.MovementAttack:
		return "Attack on " + m.ToName
	case support.MovementRaid:
		return "Raid on " + m.ToName
	case support.MovementSpy:
		return "Scouting " + m.ToName
	}
	return movementName(m.MovementType) + " " + m.ToName
}

// showCounts reports whether the village sees the units of a party: its
// own parties, and the reinforcements its owner sends it
// (16_incomming.tpl:40-57 showed "?" for anyone else's).
func showCounts(v *village_overview.Village, m village_overview.TroopMovement) bool {
	if m.FromVillageID == v.VillageID {
		return true
	}
	return m.MovementType == support.MovementReinforce && m.FromPlayerID == v.PlayerID
}

// carryCapacity is what a party can carry (16_incomming.tpl:169).
func carryCapacity(troops support.Troops) int64 {
	var total int64
	for tt, n := range troops {
		if stats, ok := support.UnitStatsOf(tt); ok {
			total += n * int64(stats.Capacity)
		}
	}
	return total
}

func hasCatapults(troops support.Troops) bool {
	for tt, n := range troops {
		if n > 0 && support.IsCatapult(tt) {
			return true
		}
	}
	return false
}

// targetName names a catapult target (16_walking.tpl:68-71): "Random"
// for none.
func targetName(t support.BuildingType) string {
	if t == 0 {
		return "Random"
	}
	return t.Name()
}

// secondTargetName is the second row's target, "-" without one.
func secondTargetName(m village_overview.TroopMovement) string {
	if !m.TwoCatapultRows {
		return "-"
	}
	return targetName(m.CatapultTarget2)
}

// fieldLayoutClass is the class of dorf1's village map, "f1".."f12" by the
// village's resource field layout (field.tpl's "f<vtype>"), which picks the
// background the fields are drawn on.
func fieldLayoutClass(v *village_overview.Village) string {
	var types [village_overview.ResourceFieldSlots]support.BuildingType
	for i := range types {
		types[i] = v.Slots[i+1].Type
	}
	return "f" + itoa(support.ResourceFieldLayoutID(types))
}

// optionSprite is the picture of a building on the new building list and
// its build page's logo: avaliable/rallypoint.tpl and Build/16.tpl drew
// the rally point without the building class the others have.
func optionSprite(buildingType support.BuildingType) string {
	if buildingType == support.RallyPoint {
		return spriteClass(buildingType, false)
	}
	return "building " + spriteClass(buildingType, false)
}

// splitResearch parts the Academy's units into those it can research now
// and those still waiting for buildings (the Prerequisites table).
func splitResearch(options []village_overview.ResearchOption) (available, locked []village_overview.ResearchOption) {
	for _, o := range options {
		if o.Locked {
			locked = append(locked, o)
		} else {
			available = append(available, o)
		}
	}
	return available, locked
}

// researchBusy marks a unit the Academy cannot start while another
// research runs (RESEARCH_IN_PROGRESS).
const researchBusy = "busy"

// researchHint is what 22_<tribe>.tpl said of a research it could not
// start: a note under the costs and the action cell's words (markup, from
// the language file). Both are empty when it can start.
func researchHint(v *village_overview.Village, o village_overview.ResearchOption) (note, act string) {
	capacity := v.Capacity()
	switch {
	case o.Cost[0] > capacity[0] || o.Cost[1] > capacity[1] || o.Cost[2] > capacity[2]:
		return "Expand warehouse", "Expand<br>warehouse"
	case o.Cost[3] > capacity[3]:
		return "Expand granary", "Expand<br>granary"
	case !v.CanAfford(o.Cost):
		if v.Production()[3] <= 0 {
			return "Your crop production is negative, you'll neaver reach the amount of requested resources.", "Too few<br>resources"
		}
		return strings.Replace(resourceReason(v, o.Cost), "Enough resources in ", "Enough resources ", 1), "Too few<br>resources"
	case v.Research != nil:
		return "", researchBusy
	}
	return "", ""
}
