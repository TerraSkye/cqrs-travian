package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*MerchantsArrived)(nil)

func init() {
	cqrs.RegisterEvent(&MerchantsArrived{})
}

type MerchantsArrived struct {
	WorldID       uuid.UUID
	TradeID       uuid.UUID
	FromVillageID uuid.UUID
	ToVillageID   uuid.UUID
	Resources     support.Resources
	MerchantCount int
}

func (e MerchantsArrived) EventType() string {
	return "MerchantsArrived"
}

func (e MerchantsArrived) AggregateID() string {
	return e.TradeID.String()
}
