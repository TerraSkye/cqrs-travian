package ui

import (
	"cqrs-travian/engine/support"
	"strconv"

	"github.com/a-h/templ"
)

func itoa(n int) string { return strconv.Itoa(n) }

// duration is the Duration column: days when a day or more, hours
// otherwise (3.tpl:79-83).
func duration(seconds int) string {
	if seconds >= 86400 {
		return strconv.Itoa(seconds/86400) + " Days"
	}
	return strconv.Itoa(seconds/3600) + " Hours"
}

// remaining splits the ticks a feature still runs into days, hours and
// minutes (3.tpl:63-72), in real time: a tick is one second.
func remaining(ticks int64) (days, hours, mins int) {
	seconds := support.SecondsOf(ticks)
	days = seconds / 86400
	hours = seconds/3600 - days*24
	mins = seconds/60 - hours*60 - days*1440
	return days, hours, mins
}

// resourceName names the resource at index i of support.Resources as the
// Plus menu does.
func resourceName(i int) string {
	return [...]string{"Lumber", "Clay", "Iron", "Crop"}[i]
}

// popup is the onclick of a row's help icon (Popup(n,6) in the original).
func popup(n int) templ.ComponentScript {
	return templ.JSFuncCall("Popup", n, 6)
}
