/*
Package archive_report moves a player's copy of a report into the Plus
archive and back: the reports list's archive and back buttons
(berichte.php, Message::archiveNotice and unarchiveNotice).

# Aggregate

The report's own stream, as delete_report's and read_report's: the
deletions and archivings of its copies.

# Business Rules

 1. That the report is in the player's list is side-loaded: the page
    archives only reports its list query returned for the player.
 2. Archiving needs a running Plus account (side-loaded from
    plus_features: the report's stream does not see it); moving back
    does not, so a lapsed Plus locks nothing in.
 3. A deleted copy cannot be archived; each side archives its own copy.
 4. Archiving an archived copy, or moving back one that is not, changes
    nothing.
*/
package archive_report

import (
	"context"
	"errors"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrNoPlus  = errors.New("the archive needs a Plus account")
	ErrDeleted = errors.New("the report was deleted")
)

var _ cqrs.Command = (*Command)(nil)

// Command archives PlayerID's copy of ReportID (Archive) or moves it
// back.
type Command struct {
	WorldID  uuid.UUID
	ReportID uuid.UUID
	PlayerID uuid.UUID
	Archive  bool
	Plus     bool
}

func (c Command) CommandType() string { return "archive_report.Command" }

func (c Command) AggregateID() string { return c.ReportID.String() }

type state struct {
	deleted  map[uuid.UUID]bool
	archived map[uuid.UUID]bool
}

func initialState() state {
	return state{deleted: map[uuid.UUID]bool{}, archived: map[uuid.UUID]bool{}}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch e := envelope.Event.(type) {
	case *events.ReportDeleted:
		s.deleted[e.PlayerID] = true
	case *events.ReportArchived:
		s.archived[e.PlayerID] = true
	case *events.ReportUnarchived:
		s.archived[e.PlayerID] = false
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if s.deleted[cmd.PlayerID] {
		return nil, ErrDeleted
	}
	if cmd.Archive == s.archived[cmd.PlayerID] {
		return nil, nil
	}
	if !cmd.Archive {
		return []cqrs.Event{&events.ReportUnarchived{WorldID: cmd.WorldID, ReportID: cmd.ReportID, PlayerID: cmd.PlayerID}}, nil
	}
	if !cmd.Plus {
		return nil, ErrNoPlus
	}
	return []cqrs.Event{&events.ReportArchived{WorldID: cmd.WorldID, ReportID: cmd.ReportID, PlayerID: cmd.PlayerID}}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.Any{}))
}
