package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*BuildingDemolitionCancelled)(nil)

func init() {
	cqrs.RegisterEvent(&BuildingDemolitionCancelled{})
}

// BuildingDemolitionCancelled records that the player stopped a demolition
// before it finished; the building keeps its level.
type BuildingDemolitionCancelled struct {
	WorldID      uuid.UUID
	VillageID    uuid.UUID
	DemolitionID uuid.UUID
	Slot         int
	BuildingType support.BuildingType
}

func (e BuildingDemolitionCancelled) EventType() string { return "BuildingDemolitionCancelled" }

func (e BuildingDemolitionCancelled) AggregateID() string { return e.VillageID.String() }
