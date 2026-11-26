package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*BuildingQueued)(nil)

func init() {
	cqrs.RegisterEvent(&BuildingQueued{})
}

type BuildingQueued struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID
	QueueID       uuid.UUID
	BuildingType  support.BuildingType
	Slot          int
	FromLevel     int
	ToLevel       int
	Cost          support.Resources
	DurationTicks int64 // Duration in game ticks
}

func (e BuildingQueued) EventType() string {
	return "BuildingQueued"
}

func (e BuildingQueued) AggregateID() string {
	return e.VillageID.String()
}
