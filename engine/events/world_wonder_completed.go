package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*WorldWonderCompleted)(nil)

func init() {
	cqrs.RegisterEvent(&WorldWonderCompleted{})
}

type WorldWonderCompleted struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	AllianceID      uuid.UUID
	CompletedAtTick int64 // Tick when world wonder reached level 100
}

func (e WorldWonderCompleted) EventType() string {
	return "WorldWonderCompleted"
}

func (e WorldWonderCompleted) AggregateID() string {
	return e.VillageID.String()
}
