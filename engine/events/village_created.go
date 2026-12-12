package events

import (
	"cqrs-travian/engine/support"
	"cqrs-travian/world"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*VillageCreated)(nil)

func init() {
	cqrs.RegisterEvent(&VillageCreated{})
}

type VillageCreated struct {
	WorldID             uuid.UUID
	PlayerID            uuid.UUID
	VillageID           uuid.UUID
	Name                string
	Coordinate          world.Coordinate
	Tribe               support.Tribe
	IsCapital           bool
	ResourceFieldLayout [18]support.BuildingType // building type per slot 1-18 (index = slot-1)
	SpeedMultiplier     int                      // the world's game speed (1x, 2x, …); 0 means 1x
	Tick                int64                    // the world's tick at creation: production counts from here
}

func (e VillageCreated) EventType() string {
	return "VillageCreated"
}

func (e VillageCreated) AggregateID() string {
	return e.VillageID.String()
}
