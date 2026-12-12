package reports

import (
	"cqrs-travian/engine/support"
	"strconv"
)

// buildingName names a building the catapults hit, by its type, or by
// its slot when the report does not know it.
func buildingName(t support.BuildingType, slot int) string {
	if name := t.Name(); name != "" {
		return name
	}
	return "Building on slot " + strconv.Itoa(slot)
}

// unitTypes lists the unit types present, in enum order.
func unitTypes(troops support.Troops) []support.TroopType {
	var out []support.TroopType
	for t := support.Legionnaire; t <= support.Elephant; t++ {
		if troops[t] > 0 {
			out = append(out, t)
		}
	}
	return out
}
