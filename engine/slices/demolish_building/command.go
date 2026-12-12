package demolish_building

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// DemolishLevelRequirement is the Main Building level required to unlock the
// demolition feature (verified T3.6 rule: Main Building level 10).
const DemolishLevelRequirement = 10

const (
	minTownSlot = 19
	maxTownSlot = 40
)

var (
	ErrVillageNotFound             = errors.New("village not found")
	ErrNotVillageOwner             = errors.New("player does not own this village")
	ErrMainBuildingTooLow          = errors.New("main building must be at least level 10 to demolish")
	ErrInvalidSlot                 = errors.New("slot must be a town building slot (19-40)")
	ErrBuildingNotFound            = errors.New("no building at this slot")
	ErrSlotBusy                    = errors.New("slot has a pending construction or upgrade")
	ErrDemolitionAlreadyInProgress = errors.New("a demolition is already in progress in this village")
	ErrDemolitionNotFound          = errors.New("demolition not found")
)

var _ cqrs.Command = (*DemolishBuildingCommand)(nil)

// DemolishBuildingCommand is issued by the player to start demolishing a town
// building down one level, via the Main Building.
type DemolishBuildingCommand struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	PlayerID  uuid.UUID
	Slot      int
}

func (c DemolishBuildingCommand) CommandType() string {
	return "demolish_building.DemolishBuildingCommand"
}

func (c DemolishBuildingCommand) AggregateID() string { return c.VillageID.String() }

var _ cqrs.Command = (*CompleteDemolitionCommand)(nil)

// CompleteDemolitionCommand is dispatched by automation when a demolition's
// timer expires, with the world's tick (CurrentTick) the building loses
// its level at.
type CompleteDemolitionCommand struct {
	WorldID      uuid.UUID
	VillageID    uuid.UUID
	DemolitionID uuid.UUID
	Slot         int
	BuildingType support.BuildingType
	NewLevel     int
	CurrentTick  int64
}

func (c CompleteDemolitionCommand) CommandType() string {
	return "demolish_building.CompleteDemolitionCommand"
}

func (c CompleteDemolitionCommand) AggregateID() string { return c.VillageID.String() }

type state struct {
	speed            int // the world's speed multiplier
	villageExists    bool
	playerID         uuid.UUID
	buildingTypes    map[int]support.BuildingType
	buildingLevels   map[int]int
	slotBusy         map[int]bool // slot has a pending BuildingQueued (construction/upgrade)
	demolitionActive bool         // a demolition is in progress somewhere in this village
	pendingDemos     map[uuid.UUID]pendingDemolition
	completedDemos   map[uuid.UUID]struct{}
}

// pendingDemolition is what a cancellation needs to say about the job.
type pendingDemolition struct {
	slot         int
	buildingType support.BuildingType
}

func initialState() state {
	return state{
		buildingTypes:  make(map[int]support.BuildingType),
		buildingLevels: make(map[int]int),
		slotBusy:       make(map[int]bool),
		pendingDemos:   make(map[uuid.UUID]pendingDemolition),
		completedDemos: make(map[uuid.UUID]struct{}),
	}
}

func mainBuildingLevel(s state) int {
	for slot, bt := range s.buildingTypes {
		if bt == support.MainBuilding {
			return s.buildingLevels[slot]
		}
	}
	return 0
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.speed = max(event.SpeedMultiplier, 1)
		s.villageExists = true
		s.playerID = event.PlayerID

	case *events.VillageConquered:
		s.playerID = event.NewOwnerID

	case *events.BuildingQueued:
		s.slotBusy[event.Slot] = true

	case *events.BuildingCompleted:
		s.buildingTypes[event.Slot] = event.BuildingType
		s.buildingLevels[event.Slot] = event.NewLevel
		s.slotBusy[event.Slot] = false

	case *events.BuildingCancelled:
		s.slotBusy[event.Slot] = false

	case *events.BuildingDemolitionQueued:
		s.demolitionActive = true
		s.pendingDemos[event.DemolitionID] = pendingDemolition{slot: event.Slot, buildingType: event.BuildingType}

	case *events.BuildingDemolished:
		s.buildingTypes[event.Slot] = event.BuildingType
		s.buildingLevels[event.Slot] = event.ToLevel
		s.demolitionActive = false
		delete(s.pendingDemos, event.DemolitionID)
		s.completedDemos[event.DemolitionID] = struct{}{}

	case *events.BuildingDemolitionCancelled:
		s.demolitionActive = false
		delete(s.pendingDemos, event.DemolitionID)
	}
	return s
}

// CancelDemolitionCommand stops a demolition in progress; the building
// keeps its level. Templates/Build/15_1.tpl offered it next to the running
// demolition.
type CancelDemolitionCommand struct {
	WorldID      uuid.UUID
	VillageID    uuid.UUID
	PlayerID     uuid.UUID
	DemolitionID uuid.UUID
}

func (c CancelDemolitionCommand) CommandType() string {
	return "demolish_building.CancelDemolitionCommand"
}

func (c CancelDemolitionCommand) AggregateID() string { return c.VillageID.String() }

func decideCancelDemolition(s state, cmd CancelDemolitionCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}
	pending, ok := s.pendingDemos[cmd.DemolitionID]
	if !ok {
		return nil, ErrDemolitionNotFound
	}
	return []cqrs.Event{
		&events.BuildingDemolitionCancelled{
			WorldID:      cmd.WorldID,
			VillageID:    cmd.VillageID,
			DemolitionID: cmd.DemolitionID,
			Slot:         pending.slot,
			BuildingType: pending.buildingType,
		},
	}, nil
}

func NewCancelDemolitionCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd CancelDemolitionCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(
		eventStore,
		initialState,
		evolve,
		decideCancelDemolition,
		cqrs.WithStreamState(cqrs.StreamExists{}))
}

// decideDemolish implements the T3.6 demolition rule (ported from
// GameEngine/Database.php addDemolition + GameEngine/Building.php
// resourceRequired/getBuildingTime):
//   - Requires Main Building level >= 10
//   - Only town buildings (slots 19-40), not resource fields
//   - Target must exist (level >= 1), not currently under construction/upgrade
//   - Only one demolition may be in progress per village at a time
//   - No resource cost/refund; duration = (time to build the current level) / 2
func decideDemolish(s state, cmd DemolishBuildingCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}
	if mainBuildingLevel(s) < DemolishLevelRequirement {
		return nil, ErrMainBuildingTooLow
	}
	if cmd.Slot < minTownSlot || cmd.Slot > maxTownSlot {
		return nil, ErrInvalidSlot
	}

	currentLevel := s.buildingLevels[cmd.Slot]
	if currentLevel < 1 {
		return nil, ErrBuildingNotFound
	}
	if s.slotBusy[cmd.Slot] {
		return nil, ErrSlotBusy
	}
	if s.demolitionActive {
		return nil, ErrDemolitionAlreadyInProgress
	}

	buildingType := s.buildingTypes[cmd.Slot]
	_, durationSecs, ok := support.BuildingCost(buildingType, currentLevel-1)
	if !ok {
		return nil, ErrBuildingNotFound
	}

	return []cqrs.Event{
		&events.BuildingDemolitionQueued{
			WorldID:       cmd.WorldID,
			VillageID:     cmd.VillageID,
			DemolitionID:  uuid.New(),
			Slot:          cmd.Slot,
			BuildingType:  buildingType,
			FromLevel:     currentLevel,
			ToLevel:       currentLevel - 1,
			DurationTicks: support.TicksFor(durationSecs/2, s.speed),
		},
	}, nil
}

func decideCompleteDemolition(s state, cmd CompleteDemolitionCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if _, done := s.completedDemos[cmd.DemolitionID]; done {
		return nil, nil
	}
	if _, ok := s.pendingDemos[cmd.DemolitionID]; !ok {
		return nil, ErrDemolitionNotFound
	}

	return []cqrs.Event{
		&events.BuildingDemolished{
			WorldID:      cmd.WorldID,
			VillageID:    cmd.VillageID,
			DemolitionID: cmd.DemolitionID,
			BuildingType: cmd.BuildingType,
			Slot:         cmd.Slot,
			FromLevel:    cmd.NewLevel + 1,
			ToLevel:      cmd.NewLevel,
			Tick:         cmd.CurrentTick,
		},
	}, nil
}

func NewDemolishCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd DemolishBuildingCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(
		eventStore,
		initialState,
		evolve,
		decideDemolish,
		cqrs.WithStreamState(cqrs.StreamExists{}))
}

func NewCompleteDemolitionCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd CompleteDemolitionCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(
		eventStore,
		initialState,
		evolve,
		decideCompleteDemolition,
		cqrs.WithStreamState(cqrs.StreamExists{}))
}
