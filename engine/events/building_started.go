package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*BuildingStarted)(nil)

func init() {
	cqrs.RegisterEvent(&BuildingStarted{})
}

type BuildingStarted struct {
	WorldID      uuid.UUID
	VillageID    uuid.UUID
	QueueID      uuid.UUID
	BuildingType support.BuildingType
	Slot         int
	FromLevel    int
	ToLevel      int
	StartTick    int64 // Tick when construction started
	EndTick      int64 // Tick when construction completes
}

func (e BuildingStarted) EventType() string {
	return "BuildingStarted"
}

func (e BuildingStarted) AggregateID() string {
	return e.VillageID.String()
}
