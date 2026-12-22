/*
Package read_report marks a battle or scout report read by the player
opening it (berichte.php?id=, Message::getReadNotice setting viewed = 1),
so the list stops showing it "(new)" and the header's report icon goes out
once none are left unread.

# Aggregate

The report's own stream, named by its id (battle_reports.Report.ReportID,
the battle's BattleID or the scouting mission's MissionID): the battle was
decided in the stream of the movement that fought it, so the report's
stream only ever holds its readings. Both sides of a battle get the same
report, so each player's reading is its own fact: ReportRead carries the
PlayerID.

# Business Rules

 1. That the report exists, and is the player's, is side-loaded: the page
    reads only a report the player's list holds (battle_reports.Query by
    PlayerID), as neither the defender of a battle nor the report itself
    is part of this stream.
 2. Reading twice changes nothing: the first ReportRead of a player
    stands.
*/
package read_report

import (
	"context"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Command = (*Command)(nil)

// Command marks ReportID read by PlayerID, at CurrentTick.
type Command struct {
	WorldID     uuid.UUID
	ReportID    uuid.UUID
	PlayerID    uuid.UUID
	CurrentTick int64
}

func (c Command) CommandType() string { return "read_report.Command" }

func (c Command) AggregateID() string { return c.ReportID.String() }

type state struct {
	readBy map[uuid.UUID]bool
}

func initialState() state { return state{readBy: map[uuid.UUID]bool{}} }

func evolve(s state, envelope *cqrs.Envelope) state {
	if event, ok := envelope.Event.(*events.ReportRead); ok {
		s.readBy[event.PlayerID] = true
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if s.readBy[cmd.PlayerID] {
		return nil, nil
	}
	return []cqrs.Event{&events.ReportRead{WorldID: cmd.WorldID, ReportID: cmd.ReportID, PlayerID: cmd.PlayerID, ReadAtTick: cmd.CurrentTick}}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.Any{}))
}
