package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*PlayerNotesSaved)(nil)

func init() {
	cqrs.RegisterEvent(&PlayerNotesSaved{})
}

// PlayerNotesSaved is the player's notepad as saved on the Plus "Notes"
// tab of the messages (nachrichten.php?t=4, Message::createNote, which
// kept it in a file per player).
type PlayerNotesSaved struct {
	WorldID  uuid.UUID
	PlayerID uuid.UUID
	Text     string
}

func (e PlayerNotesSaved) EventType() string {
	return "PlayerNotesSaved"
}

func (e PlayerNotesSaved) AggregateID() string {
	return e.PlayerID.String()
}
