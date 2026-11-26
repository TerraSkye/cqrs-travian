package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*MerchantsReturned)(nil)

func init() {
	cqrs.RegisterEvent(&MerchantsReturned{})
}

type MerchantsReturned struct {
	WorldID       uuid.UUID
	TradeID       uuid.UUID
	VillageID     uuid.UUID
	MerchantCount int
}

func (e MerchantsReturned) EventType() string {
	return "MerchantsReturned"
}

func (e MerchantsReturned) AggregateID() string {
	return e.TradeID.String()
}
