package destroy_building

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

// Command applies a catapult attack's destruction effect to a single target
// building/field. LevelsDestroyed is the number of levels catapults tore
// down this volley — computed by the (not-yet-implemented) battle engine
// from the T3.6 formula `D = 4*sigma(ratio) * effectiveCatas *
// siegeUpgrade(lvl)` and side-loaded here, per the project's
// randomness/derived-value side-loading convention (see EVENTMODELING.md).
type Command struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	AttackerID      uuid.UUID
	Slot            int
	LevelsDestroyed int
	CatapultsUsed   int
	CurrentTick     int64 // the world's tick, side-loaded: the lower level counts from here
}

func (c Command) CommandType() string { return "destroy_building.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	villageExists  bool
	buildingTypes  map[int]support.BuildingType
	buildingLevels map[int]int
}

func initialState() state {
	return state{
		buildingTypes:  make(map[int]support.BuildingType),
		buildingLevels: make(map[int]int),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true

	case *events.BuildingCompleted:
		s.buildingTypes[event.Slot] = event.BuildingType
		s.buildingLevels[event.Slot] = event.NewLevel

	case *events.BuildingDemolished:
		s.buildingTypes[event.Slot] = event.BuildingType
		s.buildingLevels[event.Slot] = event.ToLevel

	case *events.BuildingDestroyed:
		s.buildingTypes[event.Slot] = event.BuildingType
		s.buildingLevels[event.Slot] = event.ToLevel
	}
	return s
}

// decide implements the T3.6 catapult destruction rule (verified from
// GameEngine/Automation.php resolveCatapultsDestruction + Battle.php):
//   - Catapults only decrement building levels; they never touch a
//     building's pending queue (a research/training/upgrade in progress on
//     the target continues to completion even if the building is reduced
//     to rubble mid-flight — this is intentionally NOT modelled here, i.e.
//     this slice does not evolve on or emit anything about BuildingQueued).
//   - A building can be reduced to level 0 ("rubble") but not below.
//   - Idempotent: if the target is already at level 0, further hits on it
//     are a no-op (nothing left to destroy).
//   - No ownership check — the attacker does not own the target village.
func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}

	currentLevel := s.buildingLevels[cmd.Slot]
	if currentLevel <= 0 {
		return nil, nil
	}

	newLevel := currentLevel - cmd.LevelsDestroyed
	if newLevel < 0 {
		newLevel = 0
	}

	return []cqrs.Event{
		&events.BuildingDestroyed{
			WorldID:       cmd.WorldID,
			VillageID:     cmd.VillageID,
			AttackerID:    cmd.AttackerID,
			BuildingType:  s.buildingTypes[cmd.Slot],
			Slot:          cmd.Slot,
			FromLevel:     currentLevel,
			ToLevel:       newLevel,
			CatapultsUsed: cmd.CatapultsUsed,
			Tick:          cmd.CurrentTick,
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
