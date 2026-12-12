package complete_building

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrVillageNotFound   = errors.New("village not found")
	ErrBuildingNotQueued = errors.New("building not in queue")
)

var _ cqrs.Command = (*Command)(nil)

// Command completes the queued job; the building_completion processor
// sends it with the world's tick (CurrentTick), from which the new level
// produces, stores or eats.
type Command struct {
	WorldID      uuid.UUID
	VillageID    uuid.UUID
	QueueID      uuid.UUID
	BuildingType support.BuildingType
	Slot         int
	NewLevel     int
	CurrentTick  int64
}

func (c Command) CommandType() string { return "complete_building.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	villageExists bool
	pending       map[uuid.UUID]struct{} // QueueIDs awaiting completion
	completed     map[uuid.UUID]struct{} // QueueIDs already completed (idempotency guard)
}

func initialState() state {
	return state{
		pending:   make(map[uuid.UUID]struct{}),
		completed: make(map[uuid.UUID]struct{}),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
	case *events.BuildingQueued:
		s.pending[event.QueueID] = struct{}{}
	case *events.BuildingCompleted:
		delete(s.pending, event.QueueID)
		s.completed[event.QueueID] = struct{}{}
	case *events.BuildingCancelled:
		delete(s.pending, event.QueueID)
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	// Idempotent: already completed
	if _, done := s.completed[cmd.QueueID]; done {
		return nil, nil
	}
	if _, ok := s.pending[cmd.QueueID]; !ok {
		return nil, ErrBuildingNotQueued
	}
	return []cqrs.Event{
		&events.BuildingCompleted{
			WorldID:      cmd.WorldID,
			VillageID:    cmd.VillageID,
			QueueID:      cmd.QueueID,
			BuildingType: cmd.BuildingType,
			Slot:         cmd.Slot,
			NewLevel:     cmd.NewLevel,
			Tick:         cmd.CurrentTick,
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
