package accept_trade_offer

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrVillageNotFound       = errors.New("village not found")
	ErrOfferNotFound         = errors.New("trade offer not found")
	ErrOwnVillage            = errors.New("invalid offer: it is this village's own")
	ErrAllianceOnly          = errors.New("invalid offer: for the offerer's alliance only")
	ErrTooFar                = errors.New("invalid offer: the transport takes longer than the offer allows")
	ErrInsufficientResources = errors.New("not enough resources")
	ErrTooFewMerchants       = errors.New("not enough merchants")
	ErrInvalidDistance       = errors.New("distance must be positive")
)

var _ cqrs.Command = (*Command)(nil)

// Command accepts an offer of VillageID's Marketplace for AcceptingVillageID.
// It runs on the offering village's stream, where the offer is; everything
// about the acceptor is side-loaded by the page from its village read
// model: tribe, stock, free merchants and their capacity, alliance (Nil
// without one) and the distance between the two villages.
type Command struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID // the offering village
	OfferID   uuid.UUID

	AcceptingVillageID         uuid.UUID
	AcceptingPlayerID          uuid.UUID
	AcceptingTribe             support.Tribe
	AcceptorStock              support.Resources
	AcceptorMerchantsAvailable int
	AcceptorMerchantCapacity   int64
	AcceptorAllianceID         uuid.UUID
	Distance                   float64
	CurrentTick                int64

	// OfferTradeID and PaymentTradeID name the two merchant trips; uuid.Nil
	// draws them.
	OfferTradeID   uuid.UUID
	PaymentTradeID uuid.UUID
}

func (c Command) CommandType() string { return "accept_trade_offer.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type offer struct {
	offering     support.Resources
	seeking      support.Resources
	merchants    int
	maxHours     int
	allianceOnly bool
	allianceID   uuid.UUID
}

type state struct {
	villageExists bool
	tribe         support.Tribe
	speed         int
	offers        map[uuid.UUID]offer
	trades        map[uuid.UUID]bool // merchants sent from here, by trade
}

func initialState() state {
	return state{offers: make(map[uuid.UUID]offer), trades: make(map[uuid.UUID]bool)}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.tribe = event.Tribe
		s.speed = max(event.SpeedMultiplier, 1)
	case *events.TradeOfferCreated:
		s.offers[event.OfferID] = offer{
			offering:     event.Offering,
			seeking:      event.Seeking,
			merchants:    event.MerchantCount,
			maxHours:     event.MaxHours,
			allianceOnly: event.AllianceOnly,
			allianceID:   event.AllianceID,
		}
	case *events.TradeOfferAccepted:
		delete(s.offers, event.OfferID)
	case *events.TradeOfferCancelled:
		delete(s.offers, event.OfferID)
	case *events.MerchantsSent:
		s.trades[event.TradeID] = true
	}
	return s
}

// travelTicks is how many ticks merchants of tribe need for distance
// fields in this world.
func (s state) travelTicks(tribe support.Tribe, distance float64) int64 {
	return support.TicksFor(support.MerchantTravelSeconds(tribe, distance), s.speed)
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	o, ok := s.offers[cmd.OfferID]
	if !ok {
		return nil, ErrOfferNotFound
	}
	if cmd.Distance <= 0 {
		return nil, ErrInvalidDistance
	}
	wanted, amount := support.SingleResource(o.seeking)
	if wanted < 0 || cmd.AcceptorStock[wanted] < amount {
		return nil, ErrInsufficientResources
	}
	if cmd.AcceptingVillageID == cmd.VillageID {
		return nil, ErrOwnVillage
	}
	if o.allianceOnly && o.allianceID != cmd.AcceptorAllianceID {
		return nil, ErrAllianceOnly
	}
	paymentTravel := s.travelTicks(cmd.AcceptingTribe, cmd.Distance)
	if o.maxHours > 0 && paymentTravel > int64(o.maxHours)*support.SecondsPerHour {
		return nil, ErrTooFar
	}
	needed := support.MerchantsNeeded(amount, cmd.AcceptorMerchantCapacity)
	if needed == 0 || needed > cmd.AcceptorMerchantsAvailable {
		return nil, ErrTooFewMerchants
	}
	offerTrade, paymentTrade := cmd.OfferTradeID, cmd.PaymentTradeID
	if offerTrade == uuid.Nil {
		offerTrade = uuid.New()
	}
	if paymentTrade == uuid.Nil {
		paymentTrade = uuid.New()
	}
	delivery := cmd.CurrentTick + s.travelTicks(s.tribe, cmd.Distance)
	return []cqrs.Event{
		&events.TradeOfferAccepted{
			WorldID:            cmd.WorldID,
			OfferID:            cmd.OfferID,
			AcceptingVillage:   cmd.AcceptingVillageID,
			OfferingVillage:    cmd.VillageID,
			DeliveryTick:       delivery,
			AcceptingPlayer:    cmd.AcceptingPlayerID,
			OfferTradeID:       offerTrade,
			PaymentTradeID:     paymentTrade,
			Payment:            o.seeking,
			PaymentMerchants:   needed,
			PaymentArrivalTick: cmd.CurrentTick + paymentTravel,
			Tick:               cmd.CurrentTick,
		},
		&events.MerchantsSent{
			WorldID:       cmd.WorldID,
			TradeID:       offerTrade,
			FromVillageID: cmd.VillageID,
			ToVillageID:   cmd.AcceptingVillageID,
			Resources:     o.offering,
			MerchantCount: o.merchants,
			DepartureTick: cmd.CurrentTick,
			ArrivalTick:   delivery,
		},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*PayCommand)(nil)

// PayCommand sends what the acceptor owes for an accepted offer with its
// own merchants, on the accepting village's stream; the trade_payment
// processor sends it for every TradeOfferAccepted. It is idempotent by
// TradeID.
type PayCommand struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID // the accepting village
	OfferID       uuid.UUID
	TradeID       uuid.UUID
	ToVillageID   uuid.UUID // the offering village
	Resources     support.Resources
	MerchantCount int
	DepartureTick int64
	ArrivalTick   int64
}

func (c PayCommand) CommandType() string { return "accept_trade_offer.PayCommand" }

func (c PayCommand) AggregateID() string { return c.VillageID.String() }

func decidePay(s state, cmd PayCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.trades[cmd.TradeID] {
		return nil, nil
	}
	return []cqrs.Event{
		&events.MerchantsSent{
			WorldID:       cmd.WorldID,
			TradeID:       cmd.TradeID,
			FromVillageID: cmd.VillageID,
			ToVillageID:   cmd.ToVillageID,
			Resources:     cmd.Resources,
			MerchantCount: cmd.MerchantCount,
			DepartureTick: cmd.DepartureTick,
			ArrivalTick:   cmd.ArrivalTick,
		},
		&events.ResourcesConsumed{WorldID: cmd.WorldID, VillageID: cmd.VillageID, Amount: cmd.Resources, Reason: "trade offer accepted", Tick: cmd.DepartureTick},
	}, nil
}

func NewPayCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd PayCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decidePay, cqrs.WithStreamState(cqrs.StreamExists{}))
}
