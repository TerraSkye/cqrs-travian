package reports

import (
	"net/url"
	"slices"
	"strconv"
	"time"

	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
)

// reportedAt is when a report of tick happened, as the original's
// procMtime: "today 05:50:58", counted back from the village's tick now.
func reportedAt(tick int64, v *village_overview.Village) string {
	var current int64
	if v != nil {
		current = v.CurrentTick
	}
	now := time.Now()
	day, clock := support.MessageTime(support.TickTime(tick, current, now), now)
	return day + " " + clock
}

// reportedOn is when a report of tick happened as its "Sent:" line
// shows it: "today at 05:50:58".
func reportedOn(tick int64, v *village_overview.Village) string {
	var current int64
	if v != nil {
		current = v.CurrentTick
	}
	now := time.Now()
	day, clock := support.MessageTime(support.TickTime(tick, current, now), now)
	return day + " at " + clock
}

// failed reports whether none of the attackers came back: the attacker's
// report hides the defence then (notices 3 and 19, Notice/3.tpl).
func failed(r battle_reports.Report) bool {
	t := r.NoticeType()
	return t == 3 || t == 19
}

// sentOf is the unit of the kind (ram, catapult, chief) the troops held,
// 0 when none.
func sentOf(troops support.Troops, kind func(support.TroopType) bool) support.TroopType {
	for tt, n := range troops {
		if n > 0 && kind(tt) {
			return tt
		}
	}
	return 0
}

// wallIcon is the scouted wall's icon, by the defender's tribe
// (g3<tribe>Icon.gif: 1 Roman, 2 Teuton, 3 Gaul).
func wallIcon(defender battle_reports.Side) string {
	return "/assets/gpack/travian_default/img/g/g3" + strconv.Itoa(int(defender.FirstUnit-1)/10+1) + "Icon.gif"
}

func i64(n int64) string { return strconv.FormatInt(n, 10) }

// buildingName names a building the catapults hit, by its type, or by
// its slot when the report does not know it.
func buildingName(t support.BuildingType, slot int) string {
	if name := t.Name(); name != "" {
		return name
	}
	return "Building on slot " + strconv.Itoa(slot)
}

// categories are the report kinds each tab of the list shows
// (Message::noticeType).
var categories = map[string][]int{
	"1": {8, 15, 16, 17},
	"2": {10, 11, 12, 13},
	"3": {1, 2, 3, 4, 5, 6, 7},
	"4": {0, 18, 19, 20, 21},
}

const perPage = 10

// page is the reports on this page of the list, in the chosen order, and
// the offsets of the previous and next page, -1 when there is none.
func (d pageData) page() (shown []battle_reports.Report, prev, next int) {
	var all []battle_reports.Report
	for _, r := range d.Reports {
		// The archive (t=5) holds the archived reports; every other tab
		// the rest (getNotice's archive = 0 / 1).
		if r.Archived != (d.Tab == "5") {
			continue
		}
		if kinds, ok := categories[d.Tab]; !ok || slices.Contains(kinds, r.NoticeType()) {
			all = append(all, r)
		}
	}
	if d.Asc {
		slices.Reverse(all)
	}
	from := min(max(d.Offset, 0), len(all))
	shown = all[from:min(from+perPage, len(all))]
	prev, next = -1, -1
	if from > 0 {
		prev = max(from-perPage, 0)
	}
	if from+perPage < len(all) {
		next = from + perPage
	}
	return shown, prev, next
}

// href links to the list at offset in the order, in the same category;
// the first page goes without an offset, as the legacy's Sent link
// (berichte.php?o=1&t=).
func (d pageData) href(worldPath string, offset int, asc bool) string {
	q := url.Values{}
	if offset > 0 {
		q.Set("s", strconv.Itoa(offset))
	}
	if d.Tab != "" {
		q.Set("t", d.Tab)
	}
	if asc {
		q.Set("o", "1")
	}
	if len(q) == 0 {
		return worldPath + "/berichte"
	}
	return worldPath + "/berichte?" + q.Encode()
}
