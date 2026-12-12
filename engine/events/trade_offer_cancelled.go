package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TradeOfferCancelled)(nil)

func init() {
	cqrs.RegisterEvent(&TradeOfferCancelled{})
}

// TradeOfferCancelled takes an offer off the Marketplace (Market::procRemove
// with del): the offered goods come back and the merchants are free.
type TradeOfferCancelled struct {
	WorldID   uuid.UUID
	OfferID   uuid.UUID
	VillageID uuid.UUID

	// Tick is the world tick this happened at.
	Tick int64
}

func (e TradeOfferCancelled) EventType() string {
	return "TradeOfferCancelled"
}

func (e TradeOfferCancelled) AggregateID() string {
	return e.OfferID.String()
}
