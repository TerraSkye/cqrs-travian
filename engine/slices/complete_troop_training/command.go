package complete_troop_training

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrVillageNotFound = errors.New("village not found")
	ErrNotInQueue      = errors.New("troop training not in queue")
)

var _ cqrs.Command = (*Command)(nil)

// Command is dispatched by automation each time units of a queued batch
// are done: Amount is how many finished since the last command (one per
// training time, as the original trained them one by one), never more
// than remain. TroopType is supplied by the processor from the
// TroopTrainingQueued data it tracked, CurrentTick is the world's tick the
// units are done at: they eat from then on.
type Command struct {
	WorldID     uuid.UUID
	VillageID   uuid.UUID
	QueueID     uuid.UUID
	TroopType   support.TroopType
	Amount      int
	CurrentTick int64
}

func (c Command) CommandType() string { return "complete_troop_training.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type pendingTraining struct {
	TroopType support.TroopType
	Amount    int
}

type state struct {
	villageExists bool
	pending       map[uuid.UUID]pendingTraining
	completed     map[uuid.UUID]struct{}
}

func initialState() state {
	return state{
		pending:   make(map[uuid.UUID]pendingTraining),
		completed: make(map[uuid.UUID]struct{}),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
	case *events.VillageConquered:
		// Conquest cancels the training queue (EVENTMODELING_CORRECTIONS
		// #4): nothing queued before it completes.
		for queueID := range s.pending {
			s.completed[queueID] = struct{}{}
		}
		s.pending = make(map[uuid.UUID]pendingTraining)
	case *events.TroopTrainingQueued:
		s.pending[event.QueueID] = pendingTraining{TroopType: event.TroopType, Amount: event.Amount}
	case *events.TroopTrainingCompleted:
		p := s.pending[event.QueueID]
		p.Amount -= event.Amount
		if p.Amount <= 0 {
			delete(s.pending, event.QueueID)
			s.completed[event.QueueID] = struct{}{}
		} else {
			s.pending[event.QueueID] = p
		}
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
	pending, ok := s.pending[cmd.QueueID]
	if !ok {
		return nil, ErrNotInQueue
	}
	amount := min(cmd.Amount, pending.Amount)
	if amount <= 0 {
		return nil, nil
	}
	return []cqrs.Event{
		&events.TroopTrainingCompleted{
			WorldID:   cmd.WorldID,
			VillageID: cmd.VillageID,
			QueueID:   cmd.QueueID,
			TroopType: cmd.TroopType,
			Amount:    amount,
			Tick:      cmd.CurrentTick,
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
