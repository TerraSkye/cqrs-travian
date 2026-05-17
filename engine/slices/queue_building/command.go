package queue_building

import (
	"context"
	"cqrs-travian/engine/data"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

const (
	minSlot = 1
	maxSlot = 40
	// resource field slots 1-18; building slots 19-40
	resourceFieldMaxSlot = 18
)

var (
	ErrVillageNotFound       = errors.New("village not found")
	ErrNotVillageOwner       = errors.New("player does not own this village")
	ErrInvalidSlot           = errors.New("slot must be between 1 and 40")
	ErrInvalidBuildingType   = errors.New("invalid building type")
	ErrInsufficientResources = errors.New("insufficient resources")
	ErrQueueFull             = errors.New("build queue is full for this track")
	ErrAlreadyMaxLevel       = errors.New("building is already at maximum level")
)

var _ cqrs.Command = (*Command)(nil)

type Command struct {
	WorldID      uuid.UUID
	VillageID    uuid.UUID
	PlayerID     uuid.UUID
	Slot         int                  // 1-40 field slot number
	BuildingType support.BuildingType // type to construct/upgrade
}

func (c Command) AggregateID() string {
	return c.VillageID.String()
}

type state struct {
	villageExists  bool
	playerID       uuid.UUID
	tribe          support.Tribe
	resources      support.Resources
	buildingLevels map[int]int // slot -> current level (0 = unbuilt)
	// Romans have two separate queues; others share one
	resourceFieldsQueued int // slots 1-18 in queue
	buildingsQueued      int // slots 19-40 in queue
}

func initialState() state {
	return state{
		buildingLevels: make(map[int]int),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.playerID = event.PlayerID
		s.tribe = event.Tribe
		// Legacy default: villages start with 750 of each resource
		s.resources = support.Resources{750, 750, 750, 750}
		return s

	case *events.ResourcesProduced:
		for i := range s.resources {
			s.resources[i] += event.Amount[i]
		}
		return s

	case *events.ResourcesConsumed:
		for i := range s.resources {
			s.resources[i] -= event.Amount[i]
		}
		return s

	case *events.ResourcesReceived:
		for i := range s.resources {
			s.resources[i] += event.Amount[i]
		}
		return s

	case *events.BuildingQueued:
		if event.Slot <= resourceFieldMaxSlot {
			s.resourceFieldsQueued++
		} else {
			s.buildingsQueued++
		}
		return s

	case *events.BuildingCompleted:
		s.buildingLevels[event.Slot] = event.NewLevel
		if event.Slot <= resourceFieldMaxSlot {
			s.resourceFieldsQueued--
		} else {
			s.buildingsQueued--
		}
		return s

	case *events.BuildingCancelled:
		if event.Slot <= resourceFieldMaxSlot {
			s.resourceFieldsQueued--
		} else {
			s.buildingsQueued--
		}
		return s
	}

	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}

	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}

	if cmd.Slot < minSlot || cmd.Slot > maxSlot {
		return nil, ErrInvalidSlot
	}

	maxLevel := data.MaxLevel(cmd.BuildingType)
	if maxLevel == 0 {
		return nil, ErrInvalidBuildingType
	}

	currentLevel := s.buildingLevels[cmd.Slot]
	if currentLevel >= maxLevel {
		return nil, ErrAlreadyMaxLevel
	}

	cost, durationSecs, ok := data.BuildingCost(cmd.BuildingType, currentLevel)
	if !ok {
		return nil, ErrInvalidBuildingType
	}

	// Check queue capacity: Romans have separate queues per track
	if s.tribe == support.Roman {
		if cmd.Slot <= resourceFieldMaxSlot && s.resourceFieldsQueued >= 1 {
			return nil, ErrQueueFull
		}
		if cmd.Slot > resourceFieldMaxSlot && s.buildingsQueued >= 1 {
			return nil, ErrQueueFull
		}
	} else {
		if s.resourceFieldsQueued+s.buildingsQueued >= 1 {
			return nil, ErrQueueFull
		}
	}

	// Check resources (wood=0, clay=1, iron=2, crop=3)
	for i := range cost {
		if s.resources[i] < cost[i] {
			return nil, ErrInsufficientResources
		}
	}

	queueID := uuid.New()

	return []cqrs.Event{
		&events.BuildingQueued{
			WorldID:       cmd.WorldID,
			VillageID:     cmd.VillageID,
			QueueID:       queueID,
			BuildingType:  cmd.BuildingType,
			Slot:          cmd.Slot,
			FromLevel:     currentLevel,
			ToLevel:       currentLevel + 1,
			Cost:          cost,
			DurationTicks: int64(durationSecs),
		},
		&events.ResourcesConsumed{
			WorldID:   cmd.WorldID,
			VillageID: cmd.VillageID,
			Amount:    cost,
			Reason:    "building_queued",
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
