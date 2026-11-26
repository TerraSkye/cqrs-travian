package send_troops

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
	ErrVillageNotFound  = errors.New("village not found")
	ErrNotVillageOwner  = errors.New("player does not own this village")
	ErrNoRallyPoint     = errors.New("the village has no Rally Point")
	ErrNoTroops         = errors.New("no troops selected")
	ErrNotEnoughTroops  = errors.New("not that many troops at home")
	ErrWrongTribe       = errors.New("only the tribe's own units can be sent")
	ErrSameVillage      = errors.New("you cannot attack your own village")
	ErrInvalidMovement  = errors.New("unknown movement type")
	ErrInvalidDistance  = errors.New("distance must be positive")
	ErrMovementNotFound = errors.New("movement not found")
)

// TournamentSquareThreshold is the distance from which the Tournament
// Square speeds troops up (T3.6: 30 fields).
const TournamentSquareThreshold = 30

var _ cqrs.Command = (*Command)(nil)

// Command sends Troops to TargetVillageID at Target, Distance fields away,
// as MovementType attack, raid or reinforce. CatapultTarget is the
// building catapults aim at.
type Command struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	PlayerID        uuid.UUID
	TargetVillageID uuid.UUID
	Target          world.Coordinate
	Troops          support.Troops
	MovementType    support.MovementType
	CatapultTarget  support.BuildingType
	Distance        float64
	CurrentTick     int64
}

func (c Command) CommandType() string { return "send_troops.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	villageExists bool
	playerID      uuid.UUID
	tribe         support.Tribe
	speed         int
	troops        support.Troops // at home
	slotTypes     map[int]support.BuildingType
	slotLevels    map[int]int
	away          map[uuid.UUID]bool // movements out, until they return
	returned      map[uuid.UUID]bool
}

func initialState() state {
	return state{
		troops:     make(support.Troops),
		slotTypes:  make(map[int]support.BuildingType),
		slotLevels: make(map[int]int),
		away:       make(map[uuid.UUID]bool),
		returned:   make(map[uuid.UUID]bool),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.playerID = event.PlayerID
		s.tribe = event.Tribe
		s.speed = max(event.SpeedMultiplier, 1)
	case *events.BuildingCompleted:
		s.slotTypes[event.Slot] = event.BuildingType
		s.slotLevels[event.Slot] = event.NewLevel
	case *events.BuildingDemolished:
		s.lower(event.Slot, event.ToLevel)
	case *events.BuildingDestroyed:
		s.lower(event.Slot, event.ToLevel)
	case *events.TroopTrainingCompleted:
		s.troops[event.TroopType] += int64(event.Amount)
	case *events.TroopsSent:
		for tt, n := range event.Troops {
			s.troops[tt] -= n
		}
		s.away[event.MovementID] = true
	case *events.TroopsReturned:
		for tt, n := range event.Troops {
			s.troops[tt] += n
		}
		delete(s.away, event.MovementID)
		s.returned[event.MovementID] = true
	case *events.TroopsKilled:
		for tt, n := range event.Troops {
			s.troops[tt] -= n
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

func (s state) typeLevel(t support.BuildingType) int {
	level := 0
	for slot, st := range s.slotTypes {
		if st == t && s.slotLevels[slot] > level {
			level = s.slotLevels[slot]
		}
	}
	return level
}

// TravelSeconds is how long troops take for distance fields at speed
// fields per hour, with a Tournament Square's bonus beyond the threshold.
func TravelSeconds(distance float64, speed int, tournamentSquare int) int {
	if speed <= 0 {
		return int(math.Round(distance * 3600))
	}
	fieldsPerHour := float64(speed)
	if distance >= TournamentSquareThreshold && tournamentSquare > 0 {
		fieldsPerHour *= 1 + 0.1*float64(tournamentSquare)
	}
	return int(math.Round(distance / fieldsPerHour * 3600))
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}
	if s.typeLevel(support.RallyPoint) < 1 {
		return nil, ErrNoRallyPoint
	}
	switch cmd.MovementType {
	case support.MovementAttack, support.MovementRaid:
		if cmd.TargetVillageID == cmd.VillageID {
			return nil, ErrSameVillage
		}
	case support.MovementReinforce:
	default:
		return nil, ErrInvalidMovement
	}
	if cmd.Distance <= 0 {
		return nil, ErrInvalidDistance
	}
	sent := make(support.Troops)
	var total int64
	for tt, n := range cmd.Troops {
		if n <= 0 {
			continue
		}
		if support.TribeOf(tt) != s.tribe {
			return nil, ErrWrongTribe
		}
		if n > s.troops[tt] {
			return nil, ErrNotEnoughTroops
		}
		sent[tt] = n
		total += n
	}
	if total == 0 {
		return nil, ErrNoTroops
	}
	travel := support.TicksFor(TravelSeconds(cmd.Distance, support.SlowestSpeed(sent), s.typeLevel(support.TournamentSquare)), s.speed)
	return []cqrs.Event{
		&events.TroopsSent{
			WorldID:        cmd.WorldID,
			MovementID:     uuid.New(),
			FromVillageID:  cmd.VillageID,
			ToVillageID:    cmd.TargetVillageID,
			ToX:            cmd.Target.X(),
			ToY:            cmd.Target.Y(),
			Troops:         sent,
			MovementType:   cmd.MovementType,
			DepartureTick:  cmd.CurrentTick,
			ArrivalTick:    cmd.CurrentTick + travel,
			CatapultTarget: cmd.CatapultTarget,
		},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*ReturnCommand)(nil)

// ReturnCommand brings a movement's troops home with what they carry.
type ReturnCommand struct {
	WorldID    uuid.UUID
	VillageID  uuid.UUID
	MovementID uuid.UUID
	Troops     support.Troops
	Resources  support.Resources
}

func (c ReturnCommand) CommandType() string { return "send_troops.ReturnCommand" }

func (c ReturnCommand) AggregateID() string { return c.VillageID.String() }

func decideReturn(s state, cmd ReturnCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.returned[cmd.MovementID] {
		return nil, nil
	}
	if !s.away[cmd.MovementID] {
		return nil, ErrMovementNotFound
	}
	evts := []cqrs.Event{
		&events.TroopsReturned{WorldID: cmd.WorldID, MovementID: cmd.MovementID, VillageID: cmd.VillageID, Troops: cmd.Troops, Resources: cmd.Resources},
	}
	if cmd.Resources != (support.Resources{}) {
		evts = append(evts, &events.ResourcesReceived{WorldID: cmd.WorldID, VillageID: cmd.VillageID, Amount: cmd.Resources, Source: "loot"})
	}
	return evts, nil
}

func NewReturnCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd ReturnCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideReturn, cqrs.WithStreamState(cqrs.StreamExists{}))
}
