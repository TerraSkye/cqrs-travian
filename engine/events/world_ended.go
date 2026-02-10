package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*WorldEnded)(nil)

func init() {
	cqrs.RegisterEvent(&WorldEnded{})
}

type WorldEnded struct {
	WorldID         uuid.UUID
	WinningAlliance uuid.UUID
	WinningVillage  uuid.UUID
	EndedAtTick     int64 // Tick when world ended
}

func (e WorldEnded) EventType() string {
	return cqrs.TypeName(e)
}

func (e WorldEnded) AggregateID() string {
	return e.WorldID.String()
}
