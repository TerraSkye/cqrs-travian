package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*MessageDeleted)(nil)

func init() {
	cqrs.RegisterEvent(&MessageDeleted{})
}

type MessageDeleted struct {
	WorldID   uuid.UUID
	MessageID uuid.UUID
	PlayerID  uuid.UUID
}

func (e MessageDeleted) EventType() string {
	return cqrs.TypeName(e)
}

func (e MessageDeleted) AggregateID() string {
	return e.MessageID.String()
}
