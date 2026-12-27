package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*MessageUnarchived)(nil)

func init() {
	cqrs.RegisterEvent(&MessageUnarchived{})
}

// MessageUnarchived: the recipient (PlayerID) moved the archived message back into the inbox (the archive's Back button; Database::setNorm).
type MessageUnarchived struct {
	WorldID   uuid.UUID
	MessageID uuid.UUID
	PlayerID  uuid.UUID
}

func (e MessageUnarchived) EventType() string {
	return "MessageUnarchived"
}

func (e MessageUnarchived) AggregateID() string {
	return e.MessageID.String()
}
