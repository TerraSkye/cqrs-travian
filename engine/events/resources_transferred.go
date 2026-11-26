package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ResourcesTransferred)(nil)

func init() {
	cqrs.RegisterEvent(&ResourcesTransferred{})
}

type ResourcesTransferred struct {
	WorldID       uuid.UUID
	FromVillageID uuid.UUID
	ToVillageID   uuid.UUID
	Amount        support.Resources
	MerchantCount int
}

func (e ResourcesTransferred) EventType() string {
	return "ResourcesTransferred"
}

func (e ResourcesTransferred) AggregateID() string {
	return e.FromVillageID.String()
}
