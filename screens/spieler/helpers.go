package spieler

import "cqrs-travian/engine/support"

// tribeName is the tribe as the profile names it (TRIBE1..3).
func tribeName(t support.Tribe) string {
	switch t {
	case support.Roman:
		return "Romans"
	case support.Teutons:
		return "Teutons"
	case support.Gual:
		return "Gauls"
	}
	return "-"
}

// population is the inhabitants of all the villages.
func population(list []village) int64 {
	var total int64
	for _, v := range list {
		total += v.Population
	}
	return total
}
