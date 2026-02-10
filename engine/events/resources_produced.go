package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ResourcesProduced)(nil)

func init() {
	cqrs.RegisterEvent(&ResourcesProduced{})
}

type ResourcesProduced struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	Amount    support.Resources
	TickCount int64
}

func (e ResourcesProduced) EventType() string {
	return cqrs.TypeName(e)
}

func (e ResourcesProduced) AggregateID() string {
	return e.VillageID.String()
}
