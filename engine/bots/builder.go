// Package bots holds the bot players' profiles: pure decisions over the
// read models a human player sees, which the bot_decisions processor
// turns into the ordinary commands.
package bots

import (
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
)

// Profile names a bot's way of playing.
type Profile string

const (
	// ProfileBuilder grows its villages: fields, storage and the Main
	// Building, nothing military.
	ProfileBuilder Profile = "builder"
)

// Known reports whether p is a profile the bots can play.
func Known(p Profile) bool {
	return p == ProfileBuilder
}

// Job is a building to queue: the slot and what stands or is to stand
// there.
type Job struct {
	Slot int
	Type support.BuildingType
}

// fieldCap is how far the builder takes its resource fields: level 10,
// the most outside the capital.
const fieldCap = 10

// mainBuildingCap is how far the builder takes the Main Building.
const mainBuildingCap = 10

// storageShare is how full (in percent) a store may get before the
// builder enlarges it.
const storageShare = 95

// Builder is the builder profile's next job for v, and whether it should
// queue it now: one job at a time, its wish when it can afford it, else
// it saves up. In order of wishes:
//
//  1. a Cropland when the crop would not feed the next building's people;
//  2. the Warehouse or Granary when the stock fills 95% of it (a new one
//     in the first free building slot when there is none);
//  3. the Main Building while it is below the fields' average (up to 10);
//  4. the lowest resource field below level 10, the scarcest resource
//     first.
//
// With every field at 10 and nothing else wished for, it rests.
func Builder(v *village_overview.Village) (Job, bool) {
	if len(v.Queue) > 0 || v.Demolition != nil {
		return Job{}, false
	}
	job, ok := builderWish(v)
	if !ok {
		return Job{}, false
	}
	cost, _, known := support.BuildingCost(job.Type, v.Slots[job.Slot].Level)
	if !known || !v.CanAfford(cost) {
		return Job{}, false
	}
	return job, true
}

func builderWish(v *village_overview.Village) (Job, bool) {
	if !v.FeedsMore(2) {
		if job, ok := lowestField(v, support.Cropland); ok {
			return job, true
		}
	}
	stock, capacity := v.Stock(v.CurrentTick), v.Capacity()
	if max(stock[0], stock[1], stock[2])*100 >= capacity[0]*storageShare {
		if job, ok := store(v, support.Warehouse); ok {
			return job, true
		}
	}
	if stock[3]*100 >= capacity[3]*storageShare {
		if job, ok := store(v, support.Granary); ok {
			return job, true
		}
	}
	if slot, level := highest(v, support.MainBuilding); slot != 0 && level < mainBuildingCap && level*support.ResourceFieldSlots < fieldLevels(v) {
		return Job{Slot: slot, Type: support.MainBuilding}, true
	}
	return lowestField(v, 0)
}

// lowestField is the field of buildingType (any type for 0) with the
// lowest level below fieldCap; ties go to the resource the village
// produces least of, then to the lowest slot.
func lowestField(v *village_overview.Village, buildingType support.BuildingType) (Job, bool) {
	production := v.FieldProduction()
	best, found := Job{}, false
	for slot := 1; slot <= support.ResourceFieldSlots; slot++ {
		s := v.Slots[slot]
		if s.Type == 0 || s.Level >= fieldCap || (buildingType != 0 && s.Type != buildingType) {
			continue
		}
		if !found {
			best, found = Job{Slot: slot, Type: s.Type}, true
			continue
		}
		b := v.Slots[best.Slot]
		if s.Level < b.Level || (s.Level == b.Level && production[s.Type-1] < production[b.Type-1]) {
			best = Job{Slot: slot, Type: s.Type}
		}
	}
	return best, found
}

// store is the next level of the village's Warehouse or Granary, or a new
// one in the first free building slot when there is none.
func store(v *village_overview.Village, buildingType support.BuildingType) (Job, bool) {
	if slot, level := highest(v, buildingType); slot != 0 {
		return Job{Slot: slot, Type: buildingType}, level < support.MaxLevel(buildingType)
	}
	if _, ok := support.Constructible(buildingType, v, v.Tribe, v.IsCapital); !ok {
		return Job{}, false
	}
	for slot := support.ResourceFieldSlots + 1; slot < support.RallyPointSlot; slot++ {
		if v.Slots[slot].Type == 0 {
			return Job{Slot: slot, Type: buildingType}, true
		}
	}
	return Job{}, false
}

// highest is the slot and level of the highest buildingType in v; slot 0
// when there is none.
func highest(v *village_overview.Village, buildingType support.BuildingType) (slot, level int) {
	for i, s := range v.Slots {
		if s.Type == buildingType && (slot == 0 || s.Level > level) {
			slot, level = i, s.Level
		}
	}
	return slot, level
}

// fieldLevels sums the resource fields' levels.
func fieldLevels(v *village_overview.Village) int {
	total := 0
	for slot := 1; slot <= support.ResourceFieldSlots; slot++ {
		total += v.Slots[slot].Level
	}
	return total
}
