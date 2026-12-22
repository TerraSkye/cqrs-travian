package support

import (
	"testing"
	"time"
)

func TestMessageTime(t *testing.T) {
	now := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		at        time.Time
		day, time string
	}{
		{time.Date(2026, 3, 1, 5, 50, 58, 0, time.UTC), "today", "05:50:58"},
		{time.Date(2026, 2, 28, 23, 0, 0, 0, time.UTC), "yesterday", "23:00:00"},
		{time.Date(2026, 2, 3, 7, 1, 2, 0, time.UTC), "3.02.26", "07:01:02"},
	} {
		if day, clock := MessageTime(tt.at, now); day != tt.day || clock != tt.time {
			t.Errorf("MessageTime(%v) = %q %q, want %q %q", tt.at, day, clock, tt.day, tt.time)
		}
	}
	if got := TickTime(100, 160, now); !got.Equal(now.Add(-time.Minute)) {
		t.Errorf("TickTime = %v, want a minute before now", got)
	}
}
