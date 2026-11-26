package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TradeOfferCreated)(nil)

func init() {
	cqrs.RegisterEvent(&TradeOfferCreated{})
}

type TradeOfferCreated struct {
	WorldID       uuid.UUID
	OfferID       uuid.UUID
	VillageID     uuid.UUID
	Offering      support.Resources
	Seeking       support.Resources
	MerchantCount int
	CreatedTick   int64 // Tick when offer was created
	ExpiresTick   int64 // Tick when offer expires
	MaxRange      int
}

func (e TradeOfferCreated) EventType() string {
	return "TradeOfferCreated"
}

func (e TradeOfferCreated) AggregateID() string {
	return e.OfferID.String()
}
