package events

import (
	support2 "cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*BuildingCancelled)(nil)

func init() {
	cqrs.RegisterEvent(&BuildingCancelled{})
}

type BuildingCancelled struct {
	WorldID           uuid.UUID
	VillageID         uuid.UUID
	QueueID           uuid.UUID
	BuildingType      support2.BuildingType
	Slot              int
	RefundedResources support2.Resources
}

func (e BuildingCancelled) EventType() string {
	return cqrs.TypeName(e)
}

func (e BuildingCancelled) AggregateID() string {
	return e.VillageID.String()
}
