package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*VillageRenamed)(nil)

func init() {
	cqrs.RegisterEvent(&VillageRenamed{})
}

type VillageRenamed struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	OldName   string
	NewName   string
}

func (e VillageRenamed) EventType() string {
	return "VillageRenamed"
}

func (e VillageRenamed) AggregateID() string {
	return e.VillageID.String()
}
