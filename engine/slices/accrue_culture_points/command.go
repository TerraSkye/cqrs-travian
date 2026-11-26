package accrue_culture_points

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// SecondsPerDay is the day the culture point rates are per.
const SecondsPerDay = 86400

var _ cqrs.Command = (*Command)(nil)

// Command records what the player's villages earned from FromTick to
// ToTick at RatePerDay (already at the world's speed).
type Command struct {
	WorldID    uuid.UUID
	PlayerID   uuid.UUID
	RatePerDay int64
	FromTick   int64
	ToTick     int64
}

func (c Command) CommandType() string { return "accrue_culture_points.Command" }

func (c Command) AggregateID() string { return c.PlayerID.String() }

type state struct {
	lastTick int64
	carry    int64
}

func initialState() state { return state{} }

func evolve(s state, envelope *cqrs.Envelope) state {
	if event, ok := envelope.Event.(*events.CulturePointsEarned); ok && event.TickCount > s.lastTick {
		s.lastTick = event.TickCount
		s.carry = event.Carry
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if cmd.ToTick <= s.lastTick {
		return nil, nil
	}
	elapsed := cmd.ToTick - max(cmd.FromTick, s.lastTick)
	if elapsed <= 0 {
		return nil, nil
	}
	total := s.carry + cmd.RatePerDay*elapsed*support.SecondsPerTick
	amount := total / SecondsPerDay
	carry := total - amount*SecondsPerDay
	if amount == 0 && carry == s.carry {
		return nil, nil
	}
	return []cqrs.Event{
		&events.CulturePointsEarned{WorldID: cmd.WorldID, PlayerID: cmd.PlayerID, Amount: amount, Carry: carry, TickCount: cmd.ToTick},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide)
}
