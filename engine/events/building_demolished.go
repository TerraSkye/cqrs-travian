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

	// Tick is the world tick this happened at, so a village can settle its
	// production up to it before applying the change (economy.Village).
	Tick int64
}

func (e BuildingDemolished) EventType() string {
	return "BuildingDemolished"
}

func (e BuildingDemolished) AggregateID() string {
	return e.VillageID.String()
}
