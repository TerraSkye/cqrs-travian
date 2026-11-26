package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ResourcesOverflow)(nil)

func init() {
	cqrs.RegisterEvent(&ResourcesOverflow{})
}

type ResourcesOverflow struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	Lost      support.Resources
	Capacity  support.Resources
}

func (e ResourcesOverflow) EventType() string {
	return "ResourcesOverflow"
}

func (e ResourcesOverflow) AggregateID() string {
	return e.VillageID.String()
}
