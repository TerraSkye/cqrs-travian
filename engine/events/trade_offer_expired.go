package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TradeOfferExpired)(nil)

func init() {
	cqrs.RegisterEvent(&TradeOfferExpired{})
}

type TradeOfferExpired struct {
	WorldID   uuid.UUID
	OfferID   uuid.UUID
	VillageID uuid.UUID
}

func (e TradeOfferExpired) EventType() string {
	return "TradeOfferExpired"
}

func (e TradeOfferExpired) AggregateID() string {
	return e.OfferID.String()
}
