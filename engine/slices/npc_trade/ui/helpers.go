package ui

import (
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
)

// marketLevel is the level of the village's Marketplace, 0 without one.
func marketLevel(v *village_overview.Village) int {
	level := 0
	for slot := village_overview.ResourceFieldSlots + 1; slot <= village_overview.MaxSlot; slot++ {
		if s := v.Slots[slot]; s.Type == support.Marketplace && s.Level > level {
			level = s.Level
		}
	}
	return level
}

// resourceName names the resource at index i of support.Resources.
func resourceName(i int) string {
	return [...]string{"Lumber", "Clay", "Iron", "Crop"}[i]
}
