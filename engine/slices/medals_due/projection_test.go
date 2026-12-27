package medals_due

import (
	"testing"
	"time"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/award_medals"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

func TestAWorldIsDueWeekly(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	w := uuid.New()
	handle := func(e cqrs.Event) {
		t.Helper()
		if err := handler.Handle(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	due := func(tick int64) []int {
		t.Helper()
		handle(&events.Tick{WorldID: w, TickCount: tick})
		claimed, _ := list.Claim(t.Context(), automation.ClaimRequest{MaxPerKey: 10, Lease: time.Nanosecond})
		time.Sleep(time.Millisecond)
		var weeks []int
		for _, c := range claimed {
			weeks = append(weeks, c.Item.Week)
		}
		return weeks
	}
	handle(&events.WorldCreated{WorldID: w})
	if got := due(award_medals.Interval - 1); got != nil {
		t.Errorf("before the first week is up: %v", got)
	}
	if got := due(award_medals.Interval); len(got) != 1 || got[0] != 1 {
		t.Fatalf("at the end of week 1: %v", got)
	}
	handle(&events.MedalsAwarded{WorldID: w, Week: 1})
	if got := due(award_medals.Interval + 5); got != nil {
		t.Errorf("after week 1's medals: %v", got)
	}
	if got := due(2 * award_medals.Interval); len(got) != 1 || got[0] != 2 {
		t.Errorf("at the end of week 2: %v", got)
	}
	handle(&events.WorldEnded{WorldID: w})
	if got := due(3 * award_medals.Interval); got != nil {
		t.Errorf("after the world ended: %v", got)
	}
}
