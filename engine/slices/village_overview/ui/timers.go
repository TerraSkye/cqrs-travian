package ui

import (
	"strconv"
	"time"
)

// Timers numbers the countdowns on a page "timer1", "timer2", … without
// gaps: the original client's unx.js (initCounter) walks the ids from 1
// until one is missing and ticks each span down every second, reloading
// the page when one reaches zero. A page makes one Timers and hands it to
// every component with a countdown.
type Timers struct{ n int }

func NewTimers() *Timers { return &Timers{} }

// Next returns the id of the next countdown span.
func (t *Timers) Next() string {
	t.n++
	return "timer" + strconv.Itoa(t.n)
}

// doneAt is the wall-clock time a job that needs seconds more is done, as
// the original's "done at 18:31".
func doneAt(seconds int) string {
	return time.Now().Add(time.Duration(seconds) * time.Second).Format("15:04")
}
