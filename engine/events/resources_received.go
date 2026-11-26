package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ResourcesReceived)(nil)

func init() {
	cqrs.RegisterEvent(&ResourcesReceived{})
}

type ResourcesReceived struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID
	FromVillageID uuid.UUID
	Amount        support.Resources
	Source        string
}

func (e ResourcesReceived) EventType() string {
	return "ResourcesReceived"
}

func (e ResourcesReceived) AggregateID() string {
	return e.VillageID.String()
}
