package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*BuildingRescheduled)(nil)

func init() {
	cqrs.RegisterEvent(&BuildingRescheduled{})
}

// BuildingRescheduled moves a job of the Plus waiting loop up when the
// job it waited for was cancelled (Database::removeBuilding): it starts
// at StartTick and takes DurationTicks; on the same slot it builds one
// level lower (ToLevel), the cost it paid kept.
type BuildingRescheduled struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID
	QueueID       uuid.UUID
	Slot          int
	FromLevel     int
	ToLevel       int
	StartTick     int64
	DurationTicks int64
}

func (e BuildingRescheduled) EventType() string {
	return "BuildingRescheduled"
}

func (e BuildingRescheduled) AggregateID() string {
	return e.VillageID.String()
}
