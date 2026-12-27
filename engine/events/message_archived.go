package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*MessageArchived)(nil)

func init() {
	cqrs.RegisterEvent(&MessageArchived{})
}

// MessageArchived: the recipient (PlayerID) moved the received message into the Plus archive (nachrichten.php?t=3; Database::setArchived).
type MessageArchived struct {
	WorldID   uuid.UUID
	MessageID uuid.UUID
	PlayerID  uuid.UUID
}

func (e MessageArchived) EventType() string {
	return "MessageArchived"
}

func (e MessageArchived) AggregateID() string {
	return e.MessageID.String()
}
