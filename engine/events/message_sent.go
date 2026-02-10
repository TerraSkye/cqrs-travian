package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*MessageSent)(nil)

func init() {
	cqrs.RegisterEvent(&MessageSent{})
}

type MessageSent struct {
	WorldID     uuid.UUID
	MessageID   uuid.UUID
	SenderID    uuid.UUID
	RecipientID uuid.UUID
	Subject     string
	Body        string
	SentAtTick  int64 // Tick when message was sent
}

func (e MessageSent) EventType() string {
	return cqrs.TypeName(e)
}

func (e MessageSent) AggregateID() string {
	return e.MessageID.String()
}
