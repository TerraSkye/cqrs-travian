package support

import "time"

// TickTime is the wall-clock time of tick, counted back from now, the time
// of the current tick.
func TickTime(tick, current int64, now time.Time) time.Time {
	return now.Add(-time.Duration((current-tick)*SecondsPerTick) * time.Second)
}

// MessageTime formats t as the original's Generator::procMtime did for
// messages and reports: the day ("today", "yesterday", or the date as
// 2.01.06) and the time of day (15:04:05), relative to now.
func MessageTime(t, now time.Time) (day, clock string) {
	t = t.In(now.Location())
	y, m, d := now.Date()
	switch ty, tm, td := t.Date(); {
	case ty == y && tm == m && td == d:
		day = "today"
	case t.AddDate(0, 0, 1).Year() == y && t.AddDate(0, 0, 1).YearDay() == now.YearDay():
		day = "yesterday"
	default:
		day = t.Format("2.01.06")
	}
	return day, t.Format("15:04:05")
}
