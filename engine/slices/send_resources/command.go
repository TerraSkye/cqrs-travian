package send_resources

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
// away (side-loaded by the page). CurrentTick is the world's tick; the
// stock is settled up to it before the amounts are checked.
// ProductionBonus is the player's Plus production bonus per resource in
// percent, side-loaded from the village_overview (plus_features) read model.
type Command struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	PlayerID        uuid.UUID
	ToVillageID     uuid.UUID
	Resources       support.Resources
	Distance        float64
	CurrentTick     int64
	ProductionBonus [4]int
}

func (c Command) CommandType() string { return "send_resources.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	village       economy.Village // the stock and what produces it
	villageExists bool
	playerID      uuid.UUID
	tribe         support.Tribe
	speed         int
	slotTypes     map[int]support.BuildingType
	slotLevels    map[int]int
	merchantsOut  int
	trips         map[uuid.UUID]int // trades sent from here → merchants, until they return
	delivered     map[uuid.UUID]bool
	returned      map[uuid.UUID]bool
	offers        map[uuid.UUID]int // open trade offers → merchants reserved for them
	reserved      int               // merchants held by the open trade offers
}

func initialState() state {
	return state{
		slotTypes:  make(map[int]support.BuildingType),
		slotLevels: make(map[int]int),
		trips:      make(map[uuid.UUID]int),
		delivered:  make(map[uuid.UUID]bool),
		returned:   make(map[uuid.UUID]bool),
		offers:     make(map[uuid.UUID]int),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	s.village.Apply(envelope)
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.playerID = event.PlayerID
		s.tribe = event.Tribe
		s.speed = max(event.SpeedMultiplier, 1)
	case *events.VillageConquered:
		s.playerID = event.NewOwnerID
		s.tribe = event.Tribe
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
	// Open trade offers hold their merchants (Database::totalMerchantUsed
	// counts them) until the offer is accepted or cancelled.
	case *events.TradeOfferCreated:
		s.offers[event.OfferID] = event.MerchantCount
		s.reserved += event.MerchantCount
	case *events.TradeOfferAccepted:
		s.releaseOffer(event.OfferID)
	case *events.TradeOfferCancelled:
		s.releaseOffer(event.OfferID)
	}
	return s
}

func (s *state) releaseOffer(offerID uuid.UUID) {
	s.reserved -= s.offers[offerID]
	delete(s.offers, offerID)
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
	return support.MerchantTravelSeconds(tribe, distance)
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
	s.village.Bonus = cmd.ProductionBonus
	stock := s.village.Stock(cmd.CurrentTick)
	var total int64
	for i, r := range cmd.Resources {
		if r < 0 {
			return nil, ErrNothingToSend
		}
		if r > stock[i] {
			return nil, ErrInsufficientResources
		}
		total += r
	}
	if total == 0 {
		return nil, ErrNothingToSend
	}
	needed := support.MerchantsNeeded(total, support.MerchantCapacity(s.tribe, s.typeLevel(support.TradeOffice)))
	if needed > support.Merchants(marketplace)-s.merchantsOut-s.reserved {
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
		&events.ResourcesConsumed{WorldID: cmd.WorldID, VillageID: cmd.VillageID, Amount: cmd.Resources, Reason: "merchants", Tick: cmd.CurrentTick},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*DeliverCommand)(nil)

// DeliverCommand hands the target village what the merchants brought.
// CurrentTick is the world's tick, side-loaded by the merchant_movement
// processor: the delivery is dated with it.
type DeliverCommand struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID // the target
	FromVillageID uuid.UUID
	TradeID       uuid.UUID
	Resources     support.Resources
	MerchantCount int
	CurrentTick   int64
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
		&events.ResourcesReceived{WorldID: cmd.WorldID, VillageID: cmd.VillageID, FromVillageID: cmd.FromVillageID, Amount: cmd.Resources, Source: "merchants", Tick: cmd.CurrentTick},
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
