package allianz

import (
	"cqrs-travian/engine/slices/alliances/ui"
	"cqrs-travian/infra/activity"
	"strconv"
	"time"

	"github.com/google/uuid"
)

func itoa(i int) string { return strconv.Itoa(i) }

// online is each member's status in the overview's online column, from
// when they last requested a page (infra/activity).
func (d *pageData) online() map[uuid.UUID]int {
	now := time.Now()
	out := map[uuid.UUID]int{}
	for _, m := range d.Alliance.Members {
		last, ok := activity.LastSeen(d.Alliance.WorldID, m.Username)
		out[m.PlayerID] = activity.Status(last, ok, now)
	}
	return out
}

// title is the window title allianz.php:56-82 built per tab.
func title(d *pageData) string {
	if d.Alliance == nil {
		return "Embassy"
	}
	name := d.Alliance.Tag + " - " + d.Alliance.Name
	switch d.Tab {
	case ui.TabAttacks:
		return "Alliance Attacks (" + name + ")"
	case ui.TabNews:
		return "Alliance News (" + name + ")"
	case ui.TabOptions:
		return "Alliance Options (" + name + ")"
	}
	return "Alliance " + name
}
