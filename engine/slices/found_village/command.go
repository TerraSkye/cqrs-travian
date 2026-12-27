package found_village

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"errors"
	"math"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrVillageNotFound   = errors.New("village not found")
	ErrNotVillageOwner   = errors.New("player does not own this village")
	ErrNoExpansionSlot   = errors.New("the Residence or Palace allows no further village")
	ErrNotEnoughSettlers = errors.New("three settlers must be at home")
	ErrSameLocation      = errors.New("the target is the village itself")
	ErrInvalidDistance   = errors.New("distance must be positive")
	ErrNotEnoughCulture  = errors.New("not enough culture points for another village")
)

var _ cqrs.Command = (*Command)(nil)

// Command sends three settlers from the village to found NewVillageID at
// Target. Distance (in fields), the player's CulturePoints and how many
// Villages they own are side-loaded by the caller from the read models;
// CurrentTick is the world's tick.
type Command struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID
	PlayerID      uuid.UUID
	NewVillageID  uuid.UUID
	Target        world.Coordinate
	Distance      float64
	CulturePoints int64
	Villages      int
	CurrentTick   int64
}

func (c Command) CommandType() string { return "found_village.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

// party is a party of settlers out of the village.
type party struct {
	newVillageID uuid.UUID
	troops       support.Troops
	travel       int64
	turnedBack   bool
}

type state struct {
	villageExists  bool
	playerID       uuid.UUID
	tribe          support.Tribe
	speed          int
	coordinate     world.Coordinate
	slotTypes      map[int]support.BuildingType
	slotLevels     map[int]int
	settlers       int64                // at home
	expansionsUsed int                  // parties of settlers out, villages founded or conquered from here
	parties        map[uuid.UUID]*party // settler parties out, by movement
	returned       map[uuid.UUID]bool   // movements that ended
}

func initialState() state {
	return state{slotTypes: make(map[int]support.BuildingType), slotLevels: make(map[int]int), parties: make(map[uuid.UUID]*party), returned: make(map[uuid.UUID]bool)}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.playerID = event.PlayerID
		s.tribe = event.Tribe
		s.speed = max(event.SpeedMultiplier, 1)
		s.coordinate = event.Coordinate

	case *events.VillageConquered:
		s.playerID = event.NewOwnerID
		s.tribe = event.Tribe
		s.settlers = 0

	case *events.SettlersTurnedBack:
		if p, ok := s.parties[event.MovementID]; ok {
			p.turnedBack = true
		}

	case *events.TroopsReturned:
		// A settler party back home frees its expansion slot.
		if p, ok := s.parties[event.MovementID]; ok {
			s.settlers += p.troops[support.SettlerOf(s.tribe)]
			s.expansionsUsed--
			delete(s.parties, event.MovementID)
			s.returned[event.MovementID] = true
		}

	case *events.ConquestCompleted:
		// A chief attack took a village: that is an expansion too.
		s.expansionsUsed++

	case *events.BuildingCompleted:
		s.slotTypes[event.Slot] = event.BuildingType
		s.slotLevels[event.Slot] = event.NewLevel

	case *events.BuildingDemolished:
		s.lower(event.Slot, event.ToLevel)

	case *events.BuildingDestroyed:
		s.lower(event.Slot, event.ToLevel)

	case *events.TroopTrainingCompleted:
		if event.TroopType == support.SettlerOf(s.tribe) {
			s.settlers += int64(event.Amount)
		}

	case *events.TroopsKilled:
		// Settlers at home die defending too.
		s.settlers -= event.Troops[support.SettlerOf(s.tribe)]

	case *events.TroopsStarved:
		s.settlers -= event.Own[support.SettlerOf(s.tribe)]

	case *events.TroopsSent:
		if event.MovementType == support.MovementSettle {
			s.settlers -= event.Troops[support.SettlerOf(s.tribe)]
			s.expansionsUsed++
			s.parties[event.MovementID] = &party{newVillageID: event.ToVillageID, troops: event.Troops, travel: event.ArrivalTick - event.DepartureTick}
		}
	}
	return s
}

func (s *state) lower(slot, level int) {
	s.slotLevels[slot] = level
	if level == 0 {
		delete(s.slotTypes, slot)
	}
}

// expansionSlots is how many villages the Residence or Palace allows.
func (s state) expansionSlots() int {
	slots := 0
	for slot, t := range s.slotTypes {
		slots += support.ExpansionSlots(t, s.slotLevels[slot])
	}
	return slots
}

// TravelSeconds is how long settlers take for distance fields.
func TravelSeconds(distance float64) int {
	return int(math.Round(distance / support.SettlerSpeed * 3600))
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}
	if cmd.Target == s.coordinate {
		return nil, ErrSameLocation
	}
	if cmd.Distance <= 0 {
		return nil, ErrInvalidDistance
	}
	if s.expansionsUsed >= s.expansionSlots() {
		return nil, ErrNoExpansionSlot
	}
	if cmd.CulturePoints < support.CulturePointsNeeded(cmd.Villages+1, s.speed) {
		return nil, ErrNotEnoughCulture
	}
	settler := support.SettlerOf(s.tribe)
	if s.settlers < support.SettlersPerVillage {
		return nil, ErrNotEnoughSettlers
	}

	travel := support.TicksFor(TravelSeconds(cmd.Distance), s.speed)
	return []cqrs.Event{
		&events.TroopsSent{
			WorldID:       cmd.WorldID,
			MovementID:    uuid.New(),
			FromVillageID: cmd.VillageID,
			ToVillageID:   cmd.NewVillageID,
			ToX:           cmd.Target.X(),
			ToY:           cmd.Target.Y(),
			Troops:        support.Troops{settler: support.SettlersPerVillage},
			MovementType:  support.MovementSettle,
			DepartureTick: cmd.CurrentTick,
			ArrivalTick:   cmd.CurrentTick + travel,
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
