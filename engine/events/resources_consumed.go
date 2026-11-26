package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ResourcesConsumed)(nil)

func init() {
	cqrs.RegisterEvent(&ResourcesConsumed{})
}

type ResourcesConsumed struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	Amount    support.Resources
	Reason    string
}

func (e ResourcesConsumed) EventType() string {
	return "ResourcesConsumed"
}

func (e ResourcesConsumed) AggregateID() string {
	return e.VillageID.String()
}
