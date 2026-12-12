package create_trade_offer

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
	ErrInvalidResource       = errors.New("invalid offer: no such resource")
	ErrSameResource          = errors.New("invalid offer: the same resource on both sides")
	ErrNothingOffered        = errors.New("invalid offer: both amounts must be above zero")
	ErrRatio                 = errors.New("invalid offer: at most twice as much on either side")
	ErrInsufficientResources = errors.New("not enough resources")
	ErrTooFewMerchants       = errors.New("not enough merchants")
	ErrOfferNotFound         = errors.New("trade offer not found")
)

// MaxRatio is how many times one side of an offer may exceed the other
// (Market::addOffer: m1 <= 2*m2 and m2 <= 2*m1).
const MaxRatio = 2

var _ cqrs.Command = (*Command)(nil)

// Command puts an offer on the village's Marketplace: OfferedAmount of the
// resource at index Offered (0 wood, 1 clay, 2 iron, 3 crop) for
// WantedAmount of the resource at Wanted. MaxHours limits the acceptor's
// transport time (0: none). AllianceOnly restricts the offer to the
// offerer's alliance, whose ID the page side-loads (uuid.Nil without one,
// which drops the restriction as the original did).
type Command struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	PlayerID  uuid.UUID
	OfferID   uuid.UUID // chosen by the caller; uuid.Nil draws one

	Offered       int
	OfferedAmount int64
	Wanted        int
	WantedAmount  int64
	MaxHours      int
	AllianceOnly  bool
	AllianceID    uuid.UUID
	CurrentTick   int64 // the stock is settled up to it before the offer is checked
	// ProductionBonus is the player's Plus production bonus per resource in
	// percent, side-loaded from the village_overview (plus_features) read model.
	ProductionBonus [4]int
}

func (c Command) CommandType() string { return "create_trade_offer.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type offer struct {
	offering  support.Resources
	merchants int
}

type state struct {
	village       economy.Village // the stock and what produces it
	villageExists bool
	playerID      uuid.UUID
	tribe         support.Tribe
	speed         int
	slotTypes     map[int]support.BuildingType
	slotLevels    map[int]int
	merchantsOut  int               // on trips, until they return
	trips         map[uuid.UUID]int // trade → merchants
	offers        map[uuid.UUID]offer
	reserved      int // merchants held by the open offers
}

func initialState() state {
	return state{
		slotTypes:  make(map[int]support.BuildingType),
		slotLevels: make(map[int]int),
		trips:      make(map[uuid.UUID]int),
		offers:     make(map[uuid.UUID]offer),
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
	case *events.MerchantsReturned:
		s.merchantsOut -= s.trips[event.TradeID]
		delete(s.trips, event.TradeID)
	case *events.TradeOfferCreated:
		s.offers[event.OfferID] = offer{offering: event.Offering, merchants: event.MerchantCount}
		s.reserved += event.MerchantCount
	case *events.TradeOfferAccepted:
		s.release(event.OfferID)
	case *events.TradeOfferCancelled:
		s.release(event.OfferID)
	}
	return s
}

func (s *state) release(offerID uuid.UUID) {
	s.reserved -= s.offers[offerID].merchants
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

// merchantsAvailable is Market::merchantAvail: the Marketplace's merchants
// less those on a trip and those held by open offers.
func (s state) merchantsAvailable() int {
	return support.Merchants(s.typeLevel(support.Marketplace)) - s.merchantsOut - s.reserved
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}
	if s.typeLevel(support.Marketplace) < 1 {
		return nil, ErrNoMarketplace
	}
	if cmd.Offered < 0 || cmd.Offered > 3 || cmd.Wanted < 0 || cmd.Wanted > 3 {
		return nil, ErrInvalidResource
	}
	if cmd.Offered == cmd.Wanted {
		return nil, ErrSameResource
	}
	if cmd.OfferedAmount <= 0 || cmd.WantedAmount <= 0 {
		return nil, ErrNothingOffered
	}
	if cmd.OfferedAmount > MaxRatio*cmd.WantedAmount || cmd.WantedAmount > MaxRatio*cmd.OfferedAmount {
		return nil, ErrRatio
	}
	offering := support.ResourceVector(cmd.Offered, cmd.OfferedAmount)
	s.village.Bonus = cmd.ProductionBonus
	if !s.village.CanAfford(offering, cmd.CurrentTick) {
		return nil, ErrInsufficientResources
	}
	needed := support.MerchantsNeeded(cmd.OfferedAmount, support.MerchantCapacity(s.tribe, s.typeLevel(support.TradeOffice)))
	if available := s.merchantsAvailable(); available <= 0 || needed > available {
		return nil, ErrTooFewMerchants
	}
	offerID := cmd.OfferID
	if offerID == uuid.Nil {
		offerID = uuid.New()
	}
	allianceOnly := cmd.AllianceOnly && cmd.AllianceID != uuid.Nil
	var allianceID uuid.UUID
	if allianceOnly {
		allianceID = cmd.AllianceID
	}
	return []cqrs.Event{
		&events.TradeOfferCreated{
			WorldID:       cmd.WorldID,
			OfferID:       offerID,
			VillageID:     cmd.VillageID,
			PlayerID:      cmd.PlayerID,
			Offering:      offering,
			Seeking:       support.ResourceVector(cmd.Wanted, cmd.WantedAmount),
			MerchantCount: needed,
			CreatedTick:   cmd.CurrentTick,
			MaxHours:      max(cmd.MaxHours, 0),
			AllianceOnly:  allianceOnly,
			AllianceID:    allianceID,
			Tick:          cmd.CurrentTick,
		},
		&events.ResourcesConsumed{WorldID: cmd.WorldID, VillageID: cmd.VillageID, Amount: offering, Reason: "trade offer", Tick: cmd.CurrentTick},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*CancelCommand)(nil)

// CancelCommand takes one of the village's own offers off the Marketplace;
// the offered resources come back and the merchants are free again.
type CancelCommand struct {
	WorldID     uuid.UUID
	VillageID   uuid.UUID
	PlayerID    uuid.UUID
	OfferID     uuid.UUID
	CurrentTick int64
}

func (c CancelCommand) CommandType() string { return "create_trade_offer.CancelCommand" }

func (c CancelCommand) AggregateID() string { return c.VillageID.String() }

func decideCancel(s state, cmd CancelCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}
	o, ok := s.offers[cmd.OfferID]
	if !ok {
		return nil, ErrOfferNotFound
	}
	return []cqrs.Event{
		&events.TradeOfferCancelled{WorldID: cmd.WorldID, OfferID: cmd.OfferID, VillageID: cmd.VillageID, Tick: cmd.CurrentTick},
		&events.ResourcesReceived{WorldID: cmd.WorldID, VillageID: cmd.VillageID, FromVillageID: cmd.VillageID, Amount: o.offering, Source: "trade offer cancelled", Tick: cmd.CurrentTick},
	}, nil
}

func NewCancelCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd CancelCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideCancel, cqrs.WithStreamState(cqrs.StreamExists{}))
}
