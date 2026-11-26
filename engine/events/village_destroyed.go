package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*VillageDestroyed)(nil)

func init() {
	cqrs.RegisterEvent(&VillageDestroyed{})
}

type VillageDestroyed struct {
	WorldID   uuid.UUID
	PlayerID  uuid.UUID
	VillageID uuid.UUID
}

func (e VillageDestroyed) EventType() string {
	return "VillageDestroyed"
}

func (e VillageDestroyed) AggregateID() string {
	return e.VillageID.String()
}
