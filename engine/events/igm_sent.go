package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*IGMSent)(nil)

func init() {
	cqrs.RegisterEvent(&IGMSent{})
}

// IGMSent is an in-game message the system sends a player, such as the
// welcome message on joining a world (Message::sendWelcome). SenderID is
// uuid.Nil for the system (the legacy "Support" user); AllianceID is set
// only for an alliance circular.
type IGMSent struct {
	WorldID     uuid.UUID
	MessageID   uuid.UUID
	AllianceID  uuid.UUID
	SenderID    uuid.UUID
	RecipientID uuid.UUID
	Subject     string
	Body        string
	SentAtTick  int64 // Tick when message was sent
}

func (e IGMSent) EventType() string {
	return "IGMSent"
}

func (e IGMSent) AggregateID() string {
	return e.MessageID.String()
}
