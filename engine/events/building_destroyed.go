package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*BuildingDestroyed)(nil)

func init() {
	cqrs.RegisterEvent(&BuildingDestroyed{})
}

type BuildingDestroyed struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID
	AttackerID    uuid.UUID
	BuildingType  support.BuildingType
	Slot          int
	FromLevel     int
	ToLevel       int
	CatapultsUsed int

	// Tick is the world tick this happened at, so a village can settle its
	// production up to it before applying the change (economy.Village).
	Tick int64
}

func (e BuildingDestroyed) EventType() string {
	return "BuildingDestroyed"
}

func (e BuildingDestroyed) AggregateID() string {
	return e.VillageID.String()
}
