package leave_alliance

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/alliances/aggregate"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrNotMember          = aggregate.ErrNotMember
	ErrFounderNotSelected = errors.New("founder was not selected")             // Alliance.php:526
	ErrInvalidFounder     = errors.New("invalid founder")                      // Alliance.php:543
	ErrFounderEmbassy     = errors.New("the new founder's Embassy is too low") // quitalli.tpl:43-49
)

var _ cqrs.Command = (*Command)(nil)

// Command quits the alliance (Alliance::quitally). A founder leaving
// others behind names NewFounderID, whose highest Embassy level the page
// side-loads as NewFounderEmbassyLevel (quitalli.tpl lists only members
// with an Embassy at the level support.MinEmbassyLevelForLeader asks).
type Command struct {
	WorldID                uuid.UUID
	AllianceID             uuid.UUID
	PlayerID               uuid.UUID
	NewFounderID           uuid.UUID
	NewFounderEmbassyLevel int
	CurrentTick            int64
}

func (c Command) CommandType() string { return "leave_alliance.Command" }

func (c Command) AggregateID() string { return c.AllianceID.String() }

func decide(s aggregate.State, cmd Command) ([]cqrs.Event, error) {
	if err := s.Alive(); err != nil {
		return nil, err
	}
	if !s.IsMember(cmd.PlayerID) {
		return nil, ErrNotMember
	}
	left := &events.AllianceMemberLeft{WorldID: cmd.WorldID, AllianceID: cmd.AllianceID, PlayerID: cmd.PlayerID, Tick: cmd.CurrentTick}
	if s.LeaderID == cmd.PlayerID && len(s.Members) > 1 {
		switch {
		case cmd.NewFounderID == uuid.Nil:
			return nil, ErrFounderNotSelected
		case cmd.NewFounderID == cmd.PlayerID || !s.IsMember(cmd.NewFounderID):
			return nil, ErrInvalidFounder
		case cmd.NewFounderEmbassyLevel < support.MinEmbassyLevelForLeader(len(s.Members)):
			return nil, ErrFounderEmbassy
		}
		left.NewLeaderID = cmd.NewFounderID
	}
	out := []cqrs.Event{left}
	if len(s.Members) == 1 {
		out = append(out, &events.AllianceDisbanded{WorldID: cmd.WorldID, AllianceID: cmd.AllianceID, LastMemberID: cmd.PlayerID, Tick: cmd.CurrentTick})
	}
	return out, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, aggregate.Initial, aggregate.Evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}
