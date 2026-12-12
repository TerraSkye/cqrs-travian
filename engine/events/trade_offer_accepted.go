package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TradeOfferAccepted)(nil)

func init() {
	cqrs.RegisterEvent(&TradeOfferAccepted{})
}

// TradeOfferAccepted closes an offer (Market::acceptOffer): the offered
// goods leave with the offerer's merchants as trade OfferTradeID (the
// MerchantsSent beside this event), and the acceptor owes Payment, which
// its own merchants carry as trade PaymentTradeID (sent on the acceptor's
// stream by accept_trade_offer.PayCommand).
type TradeOfferAccepted struct {
	WorldID          uuid.UUID
	OfferID          uuid.UUID
	AcceptingVillage uuid.UUID
	OfferingVillage  uuid.UUID
	DeliveryTick     int64 // Tick when resources will be delivered

	AcceptingPlayer    uuid.UUID
	OfferTradeID       uuid.UUID // the offered goods on their way to the acceptor
	PaymentTradeID     uuid.UUID // the acceptor's goods on their way to the offerer
	Payment            support.Resources
	PaymentMerchants   int
	PaymentArrivalTick int64

	// Tick is the world tick this happened at.
	Tick int64
}

func (e TradeOfferAccepted) EventType() string {
	return "TradeOfferAccepted"
}

func (e TradeOfferAccepted) AggregateID() string {
	return e.OfferID.String()
}
