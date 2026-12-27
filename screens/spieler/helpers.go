package spieler

import (
	"strconv"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
)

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

// genderName is the profile's gender (overview.tpl:115-117).
func genderName(g int) string {
	if g == 1 {
		return "Male"
	}
	return "Female"
}

// months are the birthday's month names (profile.tpl).
var months = []string{"Jan", "Feb", "Mar", "Apr", "May", "June", "July", "Aug", "Sep", "Oct", "Nov", "Dec"}

// blank is n, or nothing for 0.
func blank(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// nextPos numbers the empty row after the last link (preference.tpl's
// $last_pos + 1; 1 without links).
func nextPos(links []events.DirectLink) int {
	if len(links) == 0 {
		return 1
	}
	return links[len(links)-1].Pos + 1
}
