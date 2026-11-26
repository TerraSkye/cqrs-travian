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
}

func (e BuildingDestroyed) EventType() string {
	return "BuildingDestroyed"
}

func (e BuildingDestroyed) AggregateID() string {
	return e.VillageID.String()
}
