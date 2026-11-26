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
	ToLevel           int
	RefundedResources support2.Resources
	RefundRate        float64 // 1.0 for new construction (toLevel==1), 0.75 for upgrades
	WasNewBuilding    bool    // true if toLevel==1 (building removed entirely, slot cleared)
}

func (e BuildingCancelled) EventType() string {
	return "BuildingCancelled"
}

func (e BuildingCancelled) AggregateID() string {
	return e.VillageID.String()
}
