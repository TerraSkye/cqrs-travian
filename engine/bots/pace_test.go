package bots

import (
	"testing"

	"github.com/google/uuid"
)

func TestReactionIsJitteredAndScaledBySpeed(t *testing.T) {
	village := uuid.New()
	seen := map[int64]bool{}
	for tick := range int64(50) {
		d := ReactionTicks(village, tick, 1)
		if d < MinReaction || d > MaxReaction {
			t.Fatalf("tick %d: %d ticks, want %d..%d", tick, d, MinReaction, MaxReaction)
		}
		if d != ReactionTicks(village, tick, 1) {
			t.Fatalf("tick %d: not reproducible", tick)
		}
		if fast := ReactionTicks(village, tick, 10); fast != d/10 {
			t.Errorf("tick %d at 10x: %d, want %d", tick, fast, d/10)
		}
		seen[d] = true
	}
	if len(seen) < 10 {
		t.Errorf("only %d distinct delays in 50 ticks: not jittered", len(seen))
	}
	if d := ReactionTicks(village, 7, 1000); d != 1 {
		t.Errorf("at 1000x: %d ticks, want at least the next tick", d)
	}
}
