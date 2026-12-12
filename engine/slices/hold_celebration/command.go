package hold_celebration

import (
	"context"
	"cqrs-travian/engine/economy"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrVillageNotFound       = errors.New("village not found")
	ErrNotVillageOwner       = errors.New("player does not own this village")
	ErrInvalidCelebration    = errors.New("unknown celebration")
	ErrTownHallTooLow        = errors.New("the Town Hall is too low for this celebration")
	ErrCelebrationInProgress = errors.New("a celebration is already in progress")
	ErrInsufficientResources = errors.New("insufficient resources")
	ErrCelebrationNotFound   = errors.New("celebration not found")
)

var _ cqrs.Command = (*Command)(nil)

// Command holds a celebration of Type in the village. CurrentTick is the
// world's tick, side-loaded; the stock is settled up to it before the cost
// is checked. ProductionBonus is the player's Plus production bonus per
// resource in percent, side-loaded from the village_overview
// (plus_features) read model.
type Command struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	PlayerID        uuid.UUID
	Type            support.CelebrationType
	CurrentTick     int64
	ProductionBonus [4]int
}

func (c Command) CommandType() string { return "hold_celebration.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	village       economy.Village // the stock and what produces it
	villageExists bool
	playerID      uuid.UUID
	speed         int
	slotTypes     map[int]support.BuildingType
	slotLevels    map[int]int
	pending       map[uuid.UUID]*events.CelebrationStarted
	completed     map[uuid.UUID]bool
}

func initialState() state {
	return state{
		slotTypes:  make(map[int]support.BuildingType),
		slotLevels: make(map[int]int),
		pending:    make(map[uuid.UUID]*events.CelebrationStarted),
		completed:  make(map[uuid.UUID]bool),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	s.village.Apply(envelope)
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.playerID = event.PlayerID
		s.speed = max(event.SpeedMultiplier, 1)
	case *events.VillageConquered:
		s.playerID = event.NewOwnerID
	case *events.BuildingCompleted:
		s.slotTypes[event.Slot] = event.BuildingType
		s.slotLevels[event.Slot] = event.NewLevel
	case *events.BuildingDemolished:
		s.lower(event.Slot, event.ToLevel)
	case *events.BuildingDestroyed:
		s.lower(event.Slot, event.ToLevel)
	case *events.CelebrationStarted:
		s.pending[event.CelebrationID] = event
	case *events.CelebrationCompleted:
		delete(s.pending, event.CelebrationID)
		s.completed[event.CelebrationID] = true
	}
	return s
}

func (s *state) lower(slot, level int) {
	s.slotLevels[slot] = level
	if level == 0 {
		delete(s.slotTypes, slot)
	}
}

func (s state) townHallLevel() int {
	level := 0
	for slot, t := range s.slotTypes {
		if t == support.TownHall && s.slotLevels[slot] > level {
			level = s.slotLevels[slot]
		}
	}
	return level
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}
	c, ok := support.CelebrationOf(cmd.Type)
	if !ok {
		return nil, ErrInvalidCelebration
	}
	townHall := s.townHallLevel()
	if townHall < c.MinTownHall {
		return nil, ErrTownHallTooLow
	}
	if len(s.pending) > 0 {
		return nil, ErrCelebrationInProgress
	}
	s.village.Bonus = cmd.ProductionBonus
	if !s.village.CanAfford(c.Cost, cmd.CurrentTick) {
		return nil, ErrInsufficientResources
	}
	ticks := support.TicksFor(support.CelebrationDuration(cmd.Type, townHall), s.speed)
	return []cqrs.Event{
		&events.CelebrationStarted{
			WorldID:       cmd.WorldID,
			VillageID:     cmd.VillageID,
			PlayerID:      cmd.PlayerID,
			CelebrationID: uuid.New(),
			Type:          cmd.Type,
			Cost:          c.Cost,
			CulturePoints: c.CulturePoints,
			StartTick:     cmd.CurrentTick,
			EndTick:       cmd.CurrentTick + ticks,
		},
		&events.ResourcesConsumed{WorldID: cmd.WorldID, VillageID: cmd.VillageID, Amount: c.Cost, Reason: "celebration", Tick: cmd.CurrentTick},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*CompleteCommand)(nil)

// CompleteCommand ends a celebration whose time is up.
type CompleteCommand struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID
	CelebrationID uuid.UUID
}

func (c CompleteCommand) CommandType() string { return "hold_celebration.CompleteCommand" }

func (c CompleteCommand) AggregateID() string { return c.VillageID.String() }

func decideComplete(s state, cmd CompleteCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.completed[cmd.CelebrationID] {
		return nil, nil
	}
	started, ok := s.pending[cmd.CelebrationID]
	if !ok {
		return nil, ErrCelebrationNotFound
	}
	return []cqrs.Event{
		&events.CelebrationCompleted{
			WorldID:       cmd.WorldID,
			VillageID:     cmd.VillageID,
			PlayerID:      started.PlayerID,
			CelebrationID: cmd.CelebrationID,
			Type:          started.Type,
			CulturePoints: started.CulturePoints,
		},
	}, nil
}

func NewCompleteCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd CompleteCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideComplete, cqrs.WithStreamState(cqrs.StreamExists{}))
}
