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
	// StartTick is when construction starts: the tick it was queued, or
	// for a job in the Plus waiting loop the tick the job it waits for
	// (WaitsFor) is done. It is done at StartTick + DurationTicks. 0 on
	// events recorded before it was kept: the readers then count from
	// the tick they see the event at.
	StartTick int64
	WaitsFor  uuid.UUID // the job ahead in the waiting loop (Building::loopcon), uuid.Nil for none
}

func (e BuildingQueued) EventType() string {
	return "BuildingQueued"
}

func (e BuildingQueued) AggregateID() string {
	return e.VillageID.String()
}
