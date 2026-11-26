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

	// Tick is the world tick this happened at, so a village can settle its
	// production up to it before applying the change (economy.Village).
	Tick int64
}

func (e BuildingCompleted) EventType() string {
	return "BuildingCompleted"
}

func (e BuildingCompleted) AggregateID() string {
	return e.VillageID.String()
}
