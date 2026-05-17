package resource_production

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var ErrVillageNotFound = errors.New("village not found")

var _ cqrs.Command = (*Command)(nil)

// Command instructs the village aggregate to record resource production for a tick.
// The Amount is pre-calculated by the automation processor from the current field levels.
type Command struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	Amount    support.Resources
	TickCount int64
}

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	villageExists    bool
	lastProducedTick int64
}

func initialState() state { return state{} }

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true

	case *events.ResourcesProduced:
		if event.TickCount > s.lastProducedTick {
			s.lastProducedTick = event.TickCount
		}
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}

	// Idempotent: already produced for this tick or an earlier one
	if cmd.TickCount <= s.lastProducedTick {
		return nil, nil
	}

	// Don't record zero production (village has no resource fields built yet)
	var total int64
	for _, v := range cmd.Amount {
		total += v
	}
	if total == 0 {
		return nil, nil
	}

	return []cqrs.Event{
		&events.ResourcesProduced{
			WorldID:   cmd.WorldID,
			VillageID: cmd.VillageID,
			Amount:    cmd.Amount,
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
		cqrs.WithStreamState(cqrs.StreamExists{}),
	)
}
