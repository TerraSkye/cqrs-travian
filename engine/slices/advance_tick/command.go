package advance_tick

import (
	"context"
	"cqrs-travian/engine/events"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrWorldDoesNotExist = errors.New("world does not exists")
)

var _ cqrs.Command = (*Command)(nil)

type Command struct {
	WorldID   uuid.UUID
	TickCount int64
}

func (c Command) CommandType() string { return "advance_tick.Command" }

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
	case *events.WorldEnded:
		s.exists = false
		return s
	}

	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	// Check if world already exists
	if !s.exists {
		return nil, ErrWorldDoesNotExist
	}

	return []cqrs.Event{
		&events.Tick{
			WorldID:   cmd.WorldID,
			TickCount: cmd.TickCount,
		},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(
		eventStore,
		initialState,
		evolve,
		decide,
		cqrs.WithStreamState(cqrs.StreamExists{}))
}
