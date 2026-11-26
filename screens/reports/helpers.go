package reports

import "cqrs-travian/engine/support"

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
