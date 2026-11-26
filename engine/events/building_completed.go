package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*BuildingCompleted)(nil)

func init() {
	cqrs.RegisterEvent(&BuildingCompleted{})
}

type BuildingCompleted struct {
	WorldID      uuid.UUID
	VillageID    uuid.UUID
	QueueID      uuid.UUID
	BuildingType support.BuildingType
	Slot         int
	NewLevel     int
}

func (e BuildingCompleted) EventType() string {
	return "BuildingCompleted"
}

func (e BuildingCompleted) AggregateID() string {
	return e.VillageID.String()
}
