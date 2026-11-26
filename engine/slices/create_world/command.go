package create_world

import (
	"context"
	"cqrs-travian/engine/events"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrWorldAlreadyExists     = errors.New("world already exists")
	ErrInvalidMapSize         = errors.New("map size must be positive")
	ErrInvalidSpeedMultiplier = errors.New("speed multiplier must be positive")
	ErrInvalidTicksPerMinute  = errors.New("ticks per minute must be positive")
)

var _ cqrs.Command = (*Command)(nil)

type Command struct {
	WorldID         uuid.UUID
	Name            string
	Seed            int64
	TicksPerMinute  int
	SpeedMultiplier int
	MapSize         int
}

func (c Command) CommandType() string { return "create_world.Command" }

func (c Command) AggregateID() string {
	return c.WorldID.String()
}

type state struct {
	exists bool
}

func initialState() state {
	return state{}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch envelope.Event.(type) {
	case *events.WorldCreated:
		s.exists = true
		return s
	}

	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	// Check if world already exists
	if s.exists {
		return nil, ErrWorldAlreadyExists
	}

	// Validate map size
	if cmd.MapSize <= 0 {
		return nil, ErrInvalidMapSize
	}

	// Validate speed multiplier
	if cmd.SpeedMultiplier <= 0 {
		return nil, ErrInvalidSpeedMultiplier
	}

	// Validate ticks per minute
	if cmd.TicksPerMinute <= 0 {
		return nil, ErrInvalidTicksPerMinute
	}

	return []cqrs.Event{
		&events.WorldCreated{
			WorldID:         cmd.WorldID,
			Name:            cmd.Name,
			Seed:            cmd.Seed,
			TicksPerMinute:  cmd.TicksPerMinute,
			SpeedMultiplier: cmd.SpeedMultiplier,
			MapSize:         cmd.MapSize,
		},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(
		eventStore,
		initialState,
		evolve,
		decide,
		cqrs.WithStreamState(cqrs.NoStream{}))
}
