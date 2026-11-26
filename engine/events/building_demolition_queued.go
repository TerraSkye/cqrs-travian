package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*BuildingDemolitionQueued)(nil)

func init() {
	cqrs.RegisterEvent(&BuildingDemolitionQueued{})
}

// BuildingDemolitionQueued marks the start of a player-initiated demolition
// (via the Main Building). It completes later with a BuildingDemolished event
// once DurationTicks have elapsed.
type BuildingDemolitionQueued struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID
	DemolitionID  uuid.UUID
	Slot          int
	BuildingType  support.BuildingType
	FromLevel     int
	ToLevel       int
	DurationTicks int64 // Duration in game ticks
}

func (e BuildingDemolitionQueued) EventType() string {
	return "BuildingDemolitionQueued"
}

func (e BuildingDemolitionQueued) AggregateID() string {
	return e.VillageID.String()
}
