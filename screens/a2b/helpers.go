package a2b

import (
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"strconv"
	"time"
)

type pageData struct {
	WorldID  string
	Username string
	Village  *village_overview.Village
	Error    string
	Note     string

	// The form (units_<tribe>.tpl, search.tpl): the coordinates and the
	// village name as typed or prefilled, the mission preselected, and
	// whether only a raid is possible (an unoccupied oasis).
	X, Y, DName string
	Mission     int
	OasisOnly   bool

	// The confirmation (attack.tpl), when the form was submitted.
	Confirm *confirmData

	// The send-back form (sendback.tpl), for a2b?w= / ?r=.
	SendBack *sendBackData
}

type confirmData struct {
	Mission    int
	Tile       *world_map.TileReadModel
	TargetName string
	Owner      string
	Counts     [11]int64 // t1..t10, by the tribe's unit index
	Troops     support.Troops
	Catapults  int
	Seconds    int // the travel time
}

// missionName is the mission as attack.tpl:27 headed it.
func missionName(mission int) string {
	switch mission {
	case missionScout:
		return "Scout"
	case missionReinforce:
		return "Reinforcement"
	case missionAttack:
		return "Normal attack"
	case missionRaid:
		return "Raid"
	}
	return "Attack"
}

// tribeUnits lists a tribe's ten units in order (t1..t10).
func tribeUnits(tribe support.Tribe) []support.TroopType {
	var units []support.TroopType
	for t := support.Legionnaire; t <= support.GaulSettler; t++ {
		if support.TribeOf(t) == tribe {
			units = append(units, t)
		}
	}
	return units
}

// gridCell is one cell of the 3×4 troop grid (units_1.tpl): the unit's
// index within the tribe (1-10) and the cell's classes.
type gridCell struct {
	Index int
	Class string
}

// troopGrid lays the ten units out as units_<tribe>.tpl did: three rows
// of four, column by column (1 4 7 9 / 2 5 8 10 / 3 6 hero -).
func troopGrid() [][]gridCell {
	return [][]gridCell{
		{{1, "line-first column-first large"}, {4, "line-first large"}, {7, "line-first regular"}, {9, "line-first column-last small"}},
		{{2, "column-first large"}, {5, "large"}, {8, "regular"}, {10, "column-last small"}},
		{{3, "line-last column-first large"}, {6, "line-last large"}, {0, "line-last regular"}, {0, "line-last column-last"}},
	}
}

// unitAt is the tribe's unit at index (1-10), 0 for none.
func unitAt(tribe support.Tribe, index int) support.TroopType {
	units := tribeUnits(tribe)
	if index < 1 || index > len(units) {
		return 0
	}
	return units[index-1]
}

func itoa(i int) string     { return strconv.Itoa(i) }
func i64toa(i int64) string { return strconv.FormatInt(i, 10) }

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

// clockAt is the wall-clock time seconds from now ("at 18:31:07").
func clockAt(seconds int) string {
	return time.Now().Add(time.Duration(seconds) * time.Second).Format("15:04:05")
}

func karteLink(worldPath string, tileID int) string {
	return worldPath + "/karte?d=" + strconv.Itoa(tileID) + "&c=a0"
}
