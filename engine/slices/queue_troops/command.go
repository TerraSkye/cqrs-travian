package queue_troops

import (
	"context"
	"cqrs-travian/engine/economy"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

const (
	minBuildingSlot = 19
	maxBuildingSlot = 40
)

var (
	ErrVillageNotFound       = errors.New("village not found")
	ErrNotVillageOwner       = errors.New("player does not own this village")
	ErrInvalidAmount         = errors.New("amount must be at least 1")
	ErrInvalidTroopType      = errors.New("troop type is not trainable by players")
	ErrWrongTribe            = errors.New("troop type does not belong to player's tribe")
	ErrInvalidBuildingSlot   = errors.New("building slot must be between 19 and 40")
	ErrWrongTrainingBuilding = errors.New("building at slot cannot train this troop type")
	ErrBuildingNotBuilt      = errors.New("training building has not been constructed")
	ErrInsufficientResources = errors.New("insufficient resources")
)

var _ cqrs.Command = (*Command)(nil)

// Command queues Amount units of TroopType at the building on
// BuildingSlot. CurrentTick is the world's tick, side-loaded by the caller;
// the stock is settled up to it before the cost is checked.
// ProductionBonus is the player's Plus production bonus per resource in
// percent, side-loaded from the village_overview (plus_features) read model.
type Command struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	PlayerID        uuid.UUID
	TroopType       support.TroopType
	Amount          int
	BuildingSlot    int // slot 19-40 of the Barracks/Stable/Workshop/Residence/Palace
	CurrentTick     int64
	ProductionBonus [4]int
}

func (c Command) CommandType() string { return "queue_troops.Command" }

func (c Command) AggregateID() string {
	return c.VillageID.String()
}

type state struct {
	village        economy.Village // the stock and what produces it
	speed          int             // the world's speed multiplier
	villageExists  bool
	playerID       uuid.UUID
	tribe          support.Tribe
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
	s.village.Apply(envelope)
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.speed = max(event.SpeedMultiplier, 1)
		s.playerID = event.PlayerID
		s.tribe = event.Tribe
		return s

	case *events.VillageConquered:
		// The village trains its new owner's tribe.
		s.playerID = event.NewOwnerID
		s.tribe = event.Tribe
		return s

	case *events.BuildingCompleted:
		s.buildingTypes[event.Slot] = event.BuildingType
		s.buildingLevels[event.Slot] = event.NewLevel
		return s
	}

	return s
}

// troopTribe returns the tribe that owns the given troop type.
// Returns "", false for non-player troops (nature, natar).
func troopTribe(tt support.TroopType) (support.Tribe, bool) {
	switch {
	case tt >= 1 && tt <= 10:
		return support.Roman, true
	case tt >= 11 && tt <= 20:
		return support.Teutons, true
	case tt >= 21 && tt <= 30:
		return support.Gual, true
	default:
		return "", false
	}
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}

	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}

	if cmd.Amount < 1 {
		return nil, ErrInvalidAmount
	}

	validBuildings, ok := support.UnitTrainingBuildings(cmd.TroopType)
	if !ok {
		return nil, ErrInvalidTroopType
	}

	expectedTribe, _ := troopTribe(cmd.TroopType)
	if s.tribe != expectedTribe {
		return nil, ErrWrongTribe
	}

	if cmd.BuildingSlot < minBuildingSlot || cmd.BuildingSlot > maxBuildingSlot {
		return nil, ErrInvalidBuildingSlot
	}

	buildingType := s.buildingTypes[cmd.BuildingSlot]
	buildingLevel := s.buildingLevels[cmd.BuildingSlot]

	if buildingLevel < 1 {
		return nil, ErrBuildingNotBuilt
	}

	buildingOK := false
	for _, b := range validBuildings {
		if buildingType == b {
			buildingOK = true
			break
		}
	}
	if !buildingOK {
		return nil, ErrWrongTrainingBuilding
	}

	cost, ok := support.UnitCost(cmd.TroopType)
	if !ok {
		return nil, ErrInvalidTroopType
	}

	totalCost := support.Resources{
		cost[0] * int64(cmd.Amount),
		cost[1] * int64(cmd.Amount),
		cost[2] * int64(cmd.Amount),
		cost[3] * int64(cmd.Amount),
	}

	s.village.Bonus = cmd.ProductionBonus
	if !s.village.CanAfford(totalCost, cmd.CurrentTick) {
		return nil, ErrInsufficientResources
	}

	timePerUnit, _ := support.TrainingTimePerUnit(cmd.TroopType, buildingLevel)

	queueID := uuid.New()

	return []cqrs.Event{
		&events.TroopTrainingQueued{
			WorldID:       cmd.WorldID,
			VillageID:     cmd.VillageID,
			QueueID:       queueID,
			TroopType:     cmd.TroopType,
			Amount:        cmd.Amount,
			Cost:          totalCost,
			DurationTicks: support.TicksFor(int(timePerUnit), s.speed), // per unit
			BuildingSlot:  cmd.BuildingSlot,
		},
		&events.ResourcesConsumed{
			WorldID:   cmd.WorldID,
			VillageID: cmd.VillageID,
			Amount:    totalCost,
			Reason:    "troop_training_queued",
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
