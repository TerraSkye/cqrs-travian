package activity

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestStatus(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		ago  time.Duration
		want int
	}{
		{0, 1}, {9 * time.Minute, 1}, {10 * time.Minute, 2}, {23 * time.Hour, 2},
		{2 * 24 * time.Hour, 3}, {6 * 24 * time.Hour, 4}, {8 * 24 * time.Hour, 5},
	} {
		if got := Status(now.Add(-c.ago), true, now); got != c.want {
			t.Errorf("seen %s ago: status %d, want %d", c.ago, got, c.want)
		}
	}
	if got := Status(time.Time{}, false, now); got != 5 {
		t.Errorf("never seen: status %d, want 5", got)
	}
}

func TestTouchIsPerWorldAndPlayer(t *testing.T) {
	world, other := uuid.New(), uuid.New()
	at := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	Touch(world, "alice", at)
	if got, ok := LastSeen(world, "alice"); !ok || !got.Equal(at) {
		t.Errorf("alice: %v %v, want %v", got, ok, at)
	}
	if _, ok := LastSeen(other, "alice"); ok {
		t.Error("alice is seen in a world she did not request a page of")
	}
	if _, ok := LastSeen(world, "bob"); ok {
		t.Error("bob is seen without a request")
	}
}
