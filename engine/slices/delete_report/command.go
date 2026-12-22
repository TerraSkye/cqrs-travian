/*
Package delete_report takes a report out of a player's list: the boxes
ticked on the reports page and "delete" (berichte.php, Message::
removeNotice).

# Aggregate

The report's own stream, named by its id, as read_report's: the readings
and deletions of its copies.

# Business Rules

 1. That the report is in the player's list is side-loaded: the page
    deletes only the reports its list query returned for the player
    (the legacy deleted any id posted; the port keeps to the player's own).
 2. Each side of a battle deletes its own copy: the other's stays.
 3. Deleting twice changes nothing.
*/
package delete_report

import (
	"context"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Command = (*Command)(nil)

// Command deletes PlayerID's copy of ReportID.
type Command struct {
	WorldID  uuid.UUID
	ReportID uuid.UUID
	PlayerID uuid.UUID
}

func (c Command) CommandType() string { return "delete_report.Command" }

func (c Command) AggregateID() string { return c.ReportID.String() }

type state struct {
	deletedBy map[uuid.UUID]bool
}

func initialState() state { return state{deletedBy: map[uuid.UUID]bool{}} }

func evolve(s state, envelope *cqrs.Envelope) state {
	if event, ok := envelope.Event.(*events.ReportDeleted); ok {
		s.deletedBy[event.PlayerID] = true
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if s.deletedBy[cmd.PlayerID] {
		return nil, nil
	}
	return []cqrs.Event{&events.ReportDeleted{WorldID: cmd.WorldID, ReportID: cmd.ReportID, PlayerID: cmd.PlayerID}}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.Any{}))
}
