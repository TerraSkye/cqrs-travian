package complete_research

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrVillageNotFound  = errors.New("village not found")
	ErrNoActiveResearch = errors.New("no matching research in progress")
)

var _ cqrs.Command = (*Command)(nil)

// Command is dispatched by automation when a running research's EndTick is reached.
type Command struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	TroopType support.TroopType
}

func (c Command) CommandType() string { return "complete_research.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	villageExists bool
	active        support.TroopType // zero value means no active research
	hasActive     bool
	researched    map[support.TroopType]bool
}

func initialState() state {
	return state{
		researched: make(map[support.TroopType]bool),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
	case *events.VillageConquered:
		// Conquest cancels the research in progress and forgets what was
		// researched (legacy tdata reset).
		s.hasActive = false
		s.researched = make(map[support.TroopType]bool)
	case *events.ResearchStarted:
		s.active = event.TroopType
		s.hasActive = true
	case *events.ResearchCompleted:
		s.hasActive = false
		s.researched[event.TroopType] = true
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	// Idempotent: already completed
	if s.researched[cmd.TroopType] {
		return nil, nil
	}
	if !s.hasActive || s.active != cmd.TroopType {
		return nil, ErrNoActiveResearch
	}

	return []cqrs.Event{
		&events.ResearchCompleted{
			WorldID:   cmd.WorldID,
			VillageID: cmd.VillageID,
			TroopType: cmd.TroopType,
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
