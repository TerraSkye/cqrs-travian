package send_resources

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"
	"math"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrVillageNotFound       = errors.New("village not found")
	ErrNotVillageOwner       = errors.New("player does not own this village")
	ErrNoMarketplace         = errors.New("the village has no Marketplace")
	ErrSameVillage           = errors.New("you cannot send resources to the same village")
	ErrNothingToSend         = errors.New("nothing to send")
	ErrInsufficientResources = errors.New("insufficient resources")
	ErrTooFewMerchants       = errors.New("too few merchants")
	ErrInvalidDistance       = errors.New("distance must be positive")
	ErrTradeNotFound         = errors.New("trade not found")
)

var _ cqrs.Command = (*Command)(nil)

// Command sends Resources from the village to ToVillageID, Distance fields
// away (side-loaded by the page).
type Command struct {
	WorldID     uuid.UUID
	VillageID   uuid.UUID
	PlayerID    uuid.UUID
	ToVillageID uuid.UUID
	Resources   support.Resources
	Distance    float64
	CurrentTick int64
}

func (c Command) CommandType() string { return "send_resources.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	villageExists bool
	playerID      uuid.UUID
	tribe         support.Tribe
	speed         int
	resources     support.Resources
	slotTypes     map[int]support.BuildingType
	slotLevels    map[int]int
	merchantsOut  int
	trips         map[uuid.UUID]int // trades sent from here → merchants, until they return
	delivered     map[uuid.UUID]bool
	returned      map[uuid.UUID]bool
}

func initialState() state {
	return state{
		slotTypes:  make(map[int]support.BuildingType),
		slotLevels: make(map[int]int),
		trips:      make(map[uuid.UUID]int),
		delivered:  make(map[uuid.UUID]bool),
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
		s.resources = support.Resources{750, 750, 750, 750}
	case *events.ResourcesProduced:
		for i := range s.resources {
			s.resources[i] += event.Amount[i]
		}
	case *events.ResourcesReceived:
		for i := range s.resources {
			s.resources[i] += event.Amount[i]
		}
	case *events.ResourcesConsumed:
		for i := range s.resources {
			s.resources[i] -= event.Amount[i]
		}
	case *events.BuildingCompleted:
		s.slotTypes[event.Slot] = event.BuildingType
		s.slotLevels[event.Slot] = event.NewLevel
	case *events.BuildingDemolished:
		s.lower(event.Slot, event.ToLevel)
	case *events.BuildingDestroyed:
		s.lower(event.Slot, event.ToLevel)
	case *events.MerchantsSent:
		s.merchantsOut += event.MerchantCount
		s.trips[event.TradeID] = event.MerchantCount
	case *events.MerchantsArrived:
		s.delivered[event.TradeID] = true
	case *events.MerchantsReturned:
		s.merchantsOut -= s.trips[event.TradeID]
		delete(s.trips, event.TradeID)
		s.returned[event.TradeID] = true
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

// TravelSeconds is how long merchants of tribe take for distance fields.
func TravelSeconds(tribe support.Tribe, distance float64) int {
	return int(math.Round(distance / support.MerchantSpeed(tribe) * 3600))
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}
	marketplace := s.typeLevel(support.Marketplace)
	if marketplace < 1 {
		return nil, ErrNoMarketplace
	}
	if cmd.ToVillageID == cmd.VillageID {
		return nil, ErrSameVillage
	}
	if cmd.Distance <= 0 {
		return nil, ErrInvalidDistance
	}
	var total int64
	for i, r := range cmd.Resources {
		if r < 0 {
			return nil, ErrNothingToSend
		}
		if r > s.resources[i] {
			return nil, ErrInsufficientResources
		}
		total += r
	}
	if total == 0 {
		return nil, ErrNothingToSend
	}
	needed := support.MerchantsNeeded(total, support.MerchantCapacity(s.tribe, s.typeLevel(support.TradeOffice)))
	if needed > support.Merchants(marketplace)-s.merchantsOut {
		return nil, ErrTooFewMerchants
	}
	travel := support.TicksFor(TravelSeconds(s.tribe, cmd.Distance), s.speed)
	return []cqrs.Event{
		&events.MerchantsSent{
			WorldID:       cmd.WorldID,
			TradeID:       uuid.New(),
			FromVillageID: cmd.VillageID,
			ToVillageID:   cmd.ToVillageID,
			Resources:     cmd.Resources,
			MerchantCount: needed,
			DepartureTick: cmd.CurrentTick,
			ArrivalTick:   cmd.CurrentTick + travel,
		},
		&events.ResourcesConsumed{WorldID: cmd.WorldID, VillageID: cmd.VillageID, Amount: cmd.Resources, Reason: "merchants"},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*DeliverCommand)(nil)

// DeliverCommand hands the target village what the merchants brought.
type DeliverCommand struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID // the target
	FromVillageID uuid.UUID
	TradeID       uuid.UUID
	Resources     support.Resources
	MerchantCount int
}

func (c DeliverCommand) CommandType() string { return "send_resources.DeliverCommand" }

func (c DeliverCommand) AggregateID() string { return c.VillageID.String() }

func decideDeliver(s state, cmd DeliverCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.delivered[cmd.TradeID] {
		return nil, nil
	}
	return []cqrs.Event{
		&events.MerchantsArrived{WorldID: cmd.WorldID, TradeID: cmd.TradeID, FromVillageID: cmd.FromVillageID, ToVillageID: cmd.VillageID, Resources: cmd.Resources, MerchantCount: cmd.MerchantCount},
		&events.ResourcesReceived{WorldID: cmd.WorldID, VillageID: cmd.VillageID, FromVillageID: cmd.FromVillageID, Amount: cmd.Resources, Source: "merchants"},
	}, nil
}

func NewDeliverCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd DeliverCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideDeliver, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*ReturnCommand)(nil)

// ReturnCommand brings the merchants of a trade home.
type ReturnCommand struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID // the source
	TradeID   uuid.UUID
}

func (c ReturnCommand) CommandType() string { return "send_resources.ReturnCommand" }

func (c ReturnCommand) AggregateID() string { return c.VillageID.String() }

func decideReturn(s state, cmd ReturnCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.returned[cmd.TradeID] {
		return nil, nil
	}
	merchants, ok := s.trips[cmd.TradeID]
	if !ok {
		return nil, ErrTradeNotFound
	}
	return []cqrs.Event{
		&events.MerchantsReturned{WorldID: cmd.WorldID, TradeID: cmd.TradeID, VillageID: cmd.VillageID, MerchantCount: merchants},
	}, nil
}

func NewReturnCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd ReturnCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideReturn, cqrs.WithStreamState(cqrs.StreamExists{}))
}
