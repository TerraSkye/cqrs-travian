package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*MessageRead)(nil)

func init() {
	cqrs.RegisterEvent(&MessageRead{})
}

type MessageRead struct {
	WorldID    uuid.UUID
	MessageID  uuid.UUID
	ReaderID   uuid.UUID
	ReadAtTick int64 // Tick when message was read
}

func (e MessageRead) EventType() string {
	return cqrs.TypeName(e)
}

func (e MessageRead) AggregateID() string {
	return e.MessageID.String()
}
