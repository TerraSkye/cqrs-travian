/*
Package save_notes saves a player's notepad: the Plus "Notes" tab of the
messages (nachrichten.php?t=4, Templates/Message/notes.tpl,
Message::createNote).

# Aggregate

The player's stream: the Plus activations (PlusAccountActivated) and the
notes as last saved.

# Business Rules

 1. The player is the session's (side-loaded by the page).
 2. Saving needs a running Plus account at CurrentTick (createNote wrote
    only with $session->plus).
 3. The text is kept as typed (the page escapes it), at most MaxNotes
    characters.
 4. Saving the same text again records nothing.
*/
package save_notes

import (
	"context"
	"errors"
	"unicode/utf8"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// MaxNotes caps the notepad (the legacy file had no limit).
const MaxNotes = 10000

var (
	ErrNoPlus  = errors.New("notes need a Plus account")
	ErrTooLong = errors.New("the notes are too long")
)

var _ cqrs.Command = (*Command)(nil)

type Command struct {
	WorldID     uuid.UUID
	PlayerID    uuid.UUID
	Text        string
	CurrentTick int64
}

func (c Command) CommandType() string { return "save_notes.Command" }

func (c Command) AggregateID() string { return c.PlayerID.String() }

type state struct {
	plusUntil int64
	text      string
}

func initialState() state { return state{} }

func evolve(s state, envelope *cqrs.Envelope) state {
	switch e := envelope.Event.(type) {
	case *events.PlusAccountActivated:
		if e.Feature == "" || e.Feature == support.PlusAccount {
			s.plusUntil = e.ExpiresTick
		}
	case *events.PlayerNotesSaved:
		s.text = e.Text
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if s.plusUntil <= cmd.CurrentTick {
		return nil, ErrNoPlus
	}
	if utf8.RuneCountInString(cmd.Text) > MaxNotes {
		return nil, ErrTooLong
	}
	if cmd.Text == s.text {
		return nil, nil
	}
	return []cqrs.Event{&events.PlayerNotesSaved{WorldID: cmd.WorldID, PlayerID: cmd.PlayerID, Text: cmd.Text}}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.Any{}))
}
