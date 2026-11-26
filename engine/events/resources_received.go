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

	// Tick is the world tick this happened at, so a village can settle its
	// production up to it before applying the change (economy.Village).
	Tick int64
}

func (e ResourcesReceived) EventType() string {
	return "ResourcesReceived"
}

func (e ResourcesReceived) AggregateID() string {
	return e.VillageID.String()
}
