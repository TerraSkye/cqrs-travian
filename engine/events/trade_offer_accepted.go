package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TradeOfferAccepted)(nil)

func init() {
	cqrs.RegisterEvent(&TradeOfferAccepted{})
}

type TradeOfferAccepted struct {
	WorldID          uuid.UUID
	OfferID          uuid.UUID
	AcceptingVillage uuid.UUID
	OfferingVillage  uuid.UUID
	DeliveryTick     int64 // Tick when resources will be delivered
}

func (e TradeOfferAccepted) EventType() string {
	return "TradeOfferAccepted"
}

func (e TradeOfferAccepted) AggregateID() string {
	return e.OfferID.String()
}
