package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*Tick)(nil)

func init() {
	cqrs.RegisterEvent(&Tick{})
}

type Tick struct {
	WorldID   uuid.UUID
	TickCount int64
}

func (e Tick) EventType() string {
	return cqrs.TypeName(e)
}

func (e Tick) AggregateID() string {
	return e.WorldID.String()
}
