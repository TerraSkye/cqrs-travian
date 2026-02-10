package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*IGMSent)(nil)

func init() {
	cqrs.RegisterEvent(&IGMSent{})
}

type IGMSent struct {
	WorldID    uuid.UUID
	MessageID  uuid.UUID
	AllianceID uuid.UUID
	SenderID   uuid.UUID
	Subject    string
	Body       string
	SentAtTick int64 // Tick when message was sent
}

func (e IGMSent) EventType() string {
	return cqrs.TypeName(e)
}

func (e IGMSent) AggregateID() string {
	return e.MessageID.String()
}
