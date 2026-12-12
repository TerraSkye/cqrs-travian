package allianz

import (
	"cqrs-travian/engine/slices/alliances/ui"
	"strconv"
)

func itoa(i int) string { return strconv.Itoa(i) }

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
