// Package economy is a village's balance sheet as the original kept it: a
// stock of resources as of a tick, and the production rate its fields,
// processing buildings, population and troops give. Nothing records
// production; whoever needs the stock at a tick settles the production up
// to that tick first. Village aggregates embed it in their state and let
// it evolve the events that change the balance or the rate, and read
// models use it the same way.
package economy

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"

	cqrs "github.com/terraskye/eventsourcing"
)

// Slot is one building site.
type Slot struct {
	Type  support.BuildingType
	Level int
}

// Village is the part of a village that produces, stores and spends.
type Village struct {
	Exists bool
	Tribe  support.Tribe
	Speed  int

	Slots  [support.MaxSlot + 1]Slot
	Troops support.Troops // at home, the village's own
	Guests support.Troops // stationed reinforcements, who eat here too

	Balance support.Resources // as of Tick
	Tick    int64
	carry   [4]int64 // resource-seconds earned since Tick, below one unit

	// Owed is the crop the village ate beyond an empty granary, as of
	// Tick: what starvation takes out of the troops (Automation::
	// starvation's difcrop). Crop that comes in pays it first; a
	// starvation (TroopsStarved) settles it.
	Owed int64

	// Bonus is the Plus production bonus per resource, in percent (25
	// while one runs), side-loaded by the caller from plus_features: it
	// lives on the player's stream, which the village does not see. The
	// original added it to the sum of the production (Templates/Plus/2.tpl).
	// Since the stream replays with Bonus 0 and the caller sets it before
	// reading the stock, the bonus counts for the production since the
	// last balance-changing event; the village_overview read model does
	// the same at query time, so both sides agree.
	Bonus [4]int
}

// SecondsPerHour converts hourly rates.
const SecondsPerHour = 3600

// StartingResources is what every village starts with (addVillage).
var StartingResources = support.Resources{750, 750, 750, 750}

// TypeLevel is the highest level of buildingType in the village.
func (v *Village) TypeLevel(t support.BuildingType) int {
	level := 0
	for slot := 1; slot <= support.MaxSlot; slot++ {
		if v.Slots[slot].Type == t && v.Slots[slot].Level > level {
			level = v.Slots[slot].Level
		}
	}
	return level
}

// HasType reports whether buildingType stands in the village.
func (v *Village) HasType(t support.BuildingType) bool {
	for slot := 1; slot <= support.MaxSlot; slot++ {
		if v.Slots[slot].Type == t {
			return true
		}
	}
	return false
}

// Population is how many people the buildings house.
func (v *Village) Population() int {
	pop := 0
	for slot := 1; slot <= support.MaxSlot; slot++ {
		if s := v.Slots[slot]; s.Type != 0 {
			pop += support.Population(s.Type, s.Level)
		}
	}
	return pop
}

// FieldProduction is the fields' hourly output raised by the processing
// buildings, at the world's speed, before anyone eats.
func (v *Village) FieldProduction() support.Resources {
	var rate support.Resources
	for slot := 1; slot <= support.ResourceFieldSlots; slot++ {
		s := v.Slots[slot]
		prod := support.ResourceFieldProduction(s.Level)
		switch s.Type {
		case support.Woodcutter:
			rate[0] += prod
		case support.ClayPit:
			rate[1] += prod
		case support.IronMine:
			rate[2] += prod
		case support.Cropland:
			rate[3] += prod
		}
	}
	rate = support.ApplyProductionBonuses(rate, func(t support.BuildingType) float64 {
		return support.ProductionBonusPercent(t, v.TypeLevel(t))
	})
	for i := range rate {
		rate[i] *= int64(max(v.Speed, 1))
	}
	return rate
}

// FeedsMore reports whether the crop the fields grow, with the processing
// buildings and the Plus bonus but before anyone eats, feeds pop more
// people than live in the village with more than 1 to spare: a building
// that would leave less is refused, as Building::canBuild did
// ($village->allcrop - pop - soonPop - the level's pop <= 1, code 4). The
// troops' upkeep does not count there.
func (v *Village) FeedsMore(pop int) bool {
	crop := v.FieldProduction()[3] * int64(100+v.Bonus[3]) / 100
	return crop-int64(v.Population())-int64(pop) > 1
}

// CropConsumption is what the population and the troops eat per hour.
func (v *Village) CropConsumption() int64 {
	return int64(v.Population()) + support.TroopUpkeep(v.Troops) + support.TroopUpkeep(v.Guests)
}

// Rate is the hourly production by resource, raised by the Plus bonus,
// the crop net of what is eaten; it can be negative.
func (v *Village) Rate() support.Resources {
	rate := v.FieldProduction()
	for i := range rate {
		rate[i] = rate[i] * int64(100+v.Bonus[i]) / 100
	}
	rate[3] -= v.CropConsumption()
	return rate
}

// Capacity is the storage by resource: 800 without a Warehouse or
// Granary, else what they hold.
func (v *Village) Capacity() support.Resources {
	warehouse, granary := int64(0), int64(0)
	for slot := support.ResourceFieldSlots + 1; slot <= support.MaxSlot; slot++ {
		s := v.Slots[slot]
		switch s.Type {
		case support.Warehouse, support.GreatWarehouse:
			warehouse += support.StorageCapacity(s.Type, s.Level)
		case support.Granary, support.GreatGranary:
			granary += support.StorageCapacity(s.Type, s.Level)
		}
	}
	if warehouse == 0 {
		warehouse = support.BaseStorageCapacity
	}
	if granary == 0 {
		granary = support.BaseStorageCapacity
	}
	return support.Resources{warehouse, warehouse, warehouse, granary}
}

// Settle brings the balance up to tick: the rate over the elapsed ticks
// is paid in whole units (the rest carried), capped at the capacity and
// floored at zero, as Village::processProduction did.
func (v *Village) Settle(tick int64) {
	if tick <= v.Tick {
		return
	}
	elapsed := tick - v.Tick
	rate := v.Rate()
	capacity := v.Capacity()
	for i := range v.Balance {
		total := v.carry[i] + rate[i]*elapsed*support.SecondsPerTick
		units := floorDiv(total, SecondsPerHour)
		v.carry[i] = total - units*SecondsPerHour
		next := v.Balance[i] + units
		if i == cropIndex {
			// Below an empty granary the village owes crop; what it
			// grows pays that first.
			next -= v.Owed
			v.Owed = max(-next, 0)
		}
		v.Balance[i] = min(max(next, 0), capacity[i])
	}
	v.Tick = tick
}

// cropIndex is crop's place in support.Resources.
const cropIndex = 3

// payOwed pays the crop owed out of the stock, after crop came in.
func (v *Village) payOwed() {
	pay := min(v.Owed, v.Balance[cropIndex])
	v.Balance[cropIndex] -= pay
	v.Owed -= pay
}

// Starving reports whether, at tick, the village has eaten beyond an
// empty granary while it still produces less crop than it eats and
// troops eat here (Automation::starvation skipped a village without
// troops: its population alone does not starve).
func (v Village) Starving(tick int64) bool {
	v.Settle(tick)
	if v.Owed <= 0 || v.Rate()[cropIndex] >= 0 {
		return false
	}
	for _, troops := range []support.Troops{v.Troops, v.Guests} {
		for _, n := range troops {
			if n > 0 {
				return true
			}
		}
	}
	return false
}

// Stock is the balance at tick, without changing the village.
func (v Village) Stock(tick int64) support.Resources {
	v.Settle(tick)
	return v.Balance
}

// CanAfford reports whether the stock at tick covers cost.
func (v Village) CanAfford(cost support.Resources, tick int64) bool {
	stock := v.Stock(tick)
	for i := range cost {
		if stock[i] < cost[i] {
			return false
		}
	}
	return true
}

func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

func (v *Village) setLevel(slot int, t support.BuildingType, level int) {
	if slot < 1 || slot > support.MaxSlot {
		return
	}
	if t != 0 {
		v.Slots[slot].Type = t
	}
	v.Slots[slot].Level = level
	if level == 0 && slot > support.ResourceFieldSlots {
		v.Slots[slot].Type = 0
	}
}

func (v *Village) clamp() {
	capacity := v.Capacity()
	for i := range v.Balance {
		v.Balance[i] = min(max(v.Balance[i], 0), capacity[i])
	}
}

// Apply evolves the village with an event that concerns it, settling
// production up to the event's tick first. It reports whether the event
// was one it handles.
func (v *Village) Apply(envelope *cqrs.Envelope) bool {
	switch e := envelope.Event.(type) {
	case *events.VillageCreated:
		v.Exists = true
		v.Tribe = e.Tribe
		v.Speed = max(e.SpeedMultiplier, 1)
		v.Balance = StartingResources
		v.Tick = e.Tick
		v.Troops = make(support.Troops)
		v.Guests = make(support.Troops)
		for i, t := range e.ResourceFieldLayout {
			v.Slots[i+1] = Slot{Type: t}
		}
	case *events.VillageConquered:
		// The village changes hands with its stock but without its own
		// troops (Automation::sendunitsComplete wiped the units); the
		// reinforcements stay, the building losses follow as events.
		v.Settle(e.Tick)
		v.Tribe = e.Tribe
		v.Troops = make(support.Troops)
	case *events.BattleResolved:
		// On the defender's stream: the stationed reinforcements that fell.
		v.Settle(e.ResolvedTick)
		for _, losses := range e.ReinforcementLosses {
			for t, n := range losses {
				v.Guests[t] -= n
			}
		}
	case *events.BuildingCompleted:
		v.Settle(e.Tick)
		v.setLevel(e.Slot, e.BuildingType, e.NewLevel)
		v.clamp()
	case *events.BuildingDemolished:
		v.Settle(e.Tick)
		v.setLevel(e.Slot, e.BuildingType, e.ToLevel)
		v.clamp()
	case *events.BuildingDestroyed:
		v.Settle(e.Tick)
		v.setLevel(e.Slot, e.BuildingType, e.ToLevel)
		v.clamp()
	case *events.WallDamaged:
		v.Settle(e.Tick)
		v.setLevel(support.WallSlot, 0, e.NewLevel)
	case *events.ResourcesConsumed:
		v.Settle(e.Tick)
		for i := range v.Balance {
			v.Balance[i] -= e.Amount[i]
		}
		v.clamp()
	case *events.ResourcesReceived:
		v.Settle(e.Tick)
		for i := range v.Balance {
			v.Balance[i] += e.Amount[i]
		}
		v.payOwed()
		v.clamp()
	case *events.TroopsStarved:
		// The troops that starved settle what the village owed.
		v.Settle(e.Tick)
		for t, n := range e.Own {
			v.Troops[t] -= n
		}
		for _, party := range e.Reinforcements {
			for t, n := range party {
				v.Guests[t] -= n
			}
		}
		v.Owed = 0
	case *events.ResourcesRaided:
		v.Settle(e.Tick)
		for i := range v.Balance {
			v.Balance[i] -= e.Amount[i]
		}
		v.clamp()
	case *events.TroopTrainingCompleted:
		v.Settle(e.Tick)
		v.Troops[e.TroopType] += int64(e.Amount)
	case *events.TroopsSent:
		v.Settle(e.DepartureTick)
		for t, n := range e.Troops {
			v.Troops[t] -= n
		}
	case *events.TroopsReturned:
		v.Settle(e.Tick)
		for t, n := range e.Troops {
			v.Troops[t] += n
		}
	case *events.TroopsKilled:
		v.Settle(e.Tick)
		for t, n := range e.Troops {
			v.Troops[t] -= n
		}
	case *events.ReinforcementArrived:
		v.Settle(e.Tick)
		for t, n := range e.Troops {
			v.Guests[t] += n
		}
	case *events.ReinforcementRecalled:
		// Sent back: the host no longer feeds them.
		v.Settle(e.Tick)
		for t, n := range e.Troops {
			v.Guests[t] -= n
		}
	default:
		return false
	}
	return true
}
