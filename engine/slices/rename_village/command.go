/*
Package rename_village renames a village: the "Village name" boxes of
spieler.php?s=1 (Profile::updateProfile, Database::setVillageName).

# Aggregate

The village's stream: its owner and its name.

# Business Rules

 1. Only the village's owner renames it.
 2. The name is trimmed; an empty one leaves the village as it was
    (setVillageName ignored it), and so does the same name.
 3. At most 30 characters (the form's maxlength).
*/
package rename_village

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrVillageNotFound = errors.New("village not found")
	ErrNotOwner        = errors.New("player does not own this village")
	ErrNameTooLong     = errors.New("a village name is at most 30 characters")
)

var _ cqrs.Command = (*Command)(nil)

type Command struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	PlayerID  uuid.UUID
	Name      string
}

func (c Command) CommandType() string { return "rename_village.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	exists bool
	owner  uuid.UUID
	name   string
}

func initialState() state { return state{} }

func evolve(s state, envelope *cqrs.Envelope) state {
	switch e := envelope.Event.(type) {
	case *events.VillageCreated:
		s.exists, s.owner, s.name = true, e.PlayerID, e.Name
	case *events.VillageConquered:
		s.owner = e.NewOwnerID
	case *events.VillageRenamed:
		s.name = e.NewName
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.exists {
		return nil, ErrVillageNotFound
	}
	if s.owner != cmd.PlayerID {
		return nil, ErrNotOwner
	}
	name := strings.TrimSpace(cmd.Name)
	if utf8.RuneCountInString(name) > 30 {
		return nil, ErrNameTooLong
	}
	if name == "" || name == s.name {
		return nil, nil
	}
	return []cqrs.Event{&events.VillageRenamed{WorldID: cmd.WorldID, VillageID: cmd.VillageID, OldName: s.name, NewName: name}}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}
