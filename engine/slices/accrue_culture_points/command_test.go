package accrue_culture_points

import (
	"cqrs-travian/engine/events"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func TestAccrueWholePointsWithCarry(t *testing.T) {
	player, world := uuid.New(), uuid.New()
	// 24 points per day is one per hour: 5000 seconds pay one point and carry 1400 point-seconds... in rate units: 24*5000 = 120000 = 1 day + 33600.
	evts, err := decide(initialState(), Command{WorldID: world, PlayerID: player, RatePerDay: 24, FromTick: 0, ToTick: 5000})
	if err != nil || len(evts) != 1 {
		t.Fatalf("decide: %v, %v", evts, err)
	}
	earned := evts[0].(*events.CulturePointsEarned)
	if earned.Amount != 1 || earned.Carry != 33600 || earned.TickCount != 5000 {
		t.Fatalf("earned = %+v", earned)
	}
	s := evolve(initialState(), &cqrs.Envelope{Event: earned})
	if again, _ := decide(s, Command{WorldID: world, PlayerID: player, RatePerDay: 24, FromTick: 0, ToTick: 5000}); again != nil {
		t.Errorf("paid twice for the same ticks")
	}
	// Another 2200 seconds: 33600 + 52800 = 86400, exactly one point, no carry.
	next, _ := decide(s, Command{WorldID: world, PlayerID: player, RatePerDay: 24, FromTick: 5000, ToTick: 7200})
	if e := next[0].(*events.CulturePointsEarned); e.Amount != 1 || e.Carry != 0 {
		t.Errorf("next = %+v", e)
	}
}
