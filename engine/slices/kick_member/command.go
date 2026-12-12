package kick_member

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
	ErrNoPermission = aggregate.ErrNoPermission
	ErrNotMember    = aggregate.ErrNotMember
	ErrSelf         = errors.New("you can't kick yourself") // Alliance.php:462: nothing happens
	ErrNoSuccessor  = errors.New("the leader's successor must be another member")
)

var _ cqrs.Command = (*Command)(nil)

// Command expels MemberID from the alliance (Alliance::kickAlliUser).
// When the member is the leader, SuccessorID is the member with the
// highest population, side-loaded by the page from the alliances read
// model (Database::getAllMember2: members by population, Alliance.php:
// 468-474).
type Command struct {
	WorldID     uuid.UUID
	AllianceID  uuid.UUID
	PlayerID    uuid.UUID
	MemberID    uuid.UUID
	SuccessorID uuid.UUID
	CurrentTick int64
}

func (c Command) CommandType() string { return "kick_member.Command" }

func (c Command) AggregateID() string { return c.AllianceID.String() }

func decide(s aggregate.State, cmd Command) ([]cqrs.Event, error) {
	if err := s.Alive(); err != nil {
		return nil, err
	}
	if err := s.Can(cmd.PlayerID, support.PermKick); err != nil {
		return nil, err
	}
	if !s.IsMember(cmd.MemberID) {
		return nil, ErrNotMember
	}
	if cmd.MemberID == cmd.PlayerID {
		return nil, ErrSelf
	}
	kicked := &events.AllianceMemberKicked{WorldID: cmd.WorldID, AllianceID: cmd.AllianceID, PlayerID: cmd.MemberID, KickedByID: cmd.PlayerID, Tick: cmd.CurrentTick}
	if s.LeaderID == cmd.MemberID {
		if cmd.SuccessorID == uuid.Nil || cmd.SuccessorID == cmd.MemberID || !s.IsMember(cmd.SuccessorID) {
			return nil, ErrNoSuccessor
		}
		kicked.NewLeaderID = cmd.SuccessorID
	}
	return []cqrs.Event{kicked}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, aggregate.Initial, aggregate.Evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}
