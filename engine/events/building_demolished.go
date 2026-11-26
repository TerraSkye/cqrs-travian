package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*BuildingDemolished)(nil)

func init() {
	cqrs.RegisterEvent(&BuildingDemolished{})
}

type BuildingDemolished struct {
	WorldID      uuid.UUID
	VillageID    uuid.UUID
	DemolitionID uuid.UUID
	BuildingType support.BuildingType
	Slot         int
	FromLevel    int
	ToLevel      int
}

func (e BuildingDemolished) EventType() string {
	return "BuildingDemolished"
}

func (e BuildingDemolished) AggregateID() string {
	return e.VillageID.String()
}
