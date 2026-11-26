package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TradeOfferCancelled)(nil)

func init() {
	cqrs.RegisterEvent(&TradeOfferCancelled{})
}

type TradeOfferCancelled struct {
	WorldID   uuid.UUID
	OfferID   uuid.UUID
	VillageID uuid.UUID
}

func (e TradeOfferCancelled) EventType() string {
	return "TradeOfferCancelled"
}

func (e TradeOfferCancelled) AggregateID() string {
	return e.OfferID.String()
}
