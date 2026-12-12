package respond_to_invitation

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
	ErrInvitationUnknown = aggregate.ErrInvitationUnknown
	ErrAlreadyMember     = aggregate.ErrAlreadyMember
	ErrEmbassyTooLow     = errors.New("you need an Embassy to join an alliance")                      // Templates/Build/18.tpl:35
	ErrAllianceFull      = errors.New("the alliance can contain only so many members at this moment") // Alliance.php:321
)

var _ cqrs.Command = (*AcceptCommand)(nil)

// AcceptCommand joins the alliance on its invitation (Alliance::acceptInvite).
// Side-loaded by the page: EmbassyLevel of the active village,
// MemberOfAllianceID from player_alliance (uuid.Nil when none), MaxMembers
// from the alliances read model (the leader's Embassy capacity, legacy
// alidata.max), and CurrentTick.
type AcceptCommand struct {
	WorldID            uuid.UUID
	AllianceID         uuid.UUID
	InvitationID       uuid.UUID
	PlayerID           uuid.UUID
	EmbassyLevel       int
	MemberOfAllianceID uuid.UUID
	MaxMembers         int
	CurrentTick        int64
}

func (c AcceptCommand) CommandType() string { return "respond_to_invitation.AcceptCommand" }

func (c AcceptCommand) AggregateID() string { return c.AllianceID.String() }

func decideAccept(s aggregate.State, cmd AcceptCommand) ([]cqrs.Event, error) {
	if err := s.Alive(); err != nil {
		return nil, err
	}
	inv, ok := s.Invitations[cmd.InvitationID]
	if !ok || inv.InviteeID != cmd.PlayerID {
		return nil, ErrInvitationUnknown
	}
	if cmd.MemberOfAllianceID != uuid.Nil || s.IsMember(cmd.PlayerID) {
		return nil, ErrAlreadyMember
	}
	if cmd.EmbassyLevel < support.EmbassyLevelToJoin {
		return nil, ErrEmbassyTooLow
	}
	if len(s.Members) >= cmd.MaxMembers {
		return nil, ErrAllianceFull
	}
	return []cqrs.Event{
		&events.AllianceInvitationAccepted{
			WorldID:      cmd.WorldID,
			AllianceID:   cmd.AllianceID,
			InvitationID: cmd.InvitationID,
			PlayerID:     cmd.PlayerID,
			Tick:         cmd.CurrentTick,
		},
		&events.AllianceMemberJoined{
			WorldID:    cmd.WorldID,
			AllianceID: cmd.AllianceID,
			PlayerID:   cmd.PlayerID,
			Role:       support.AllianceRoleMember,
			Tick:       cmd.CurrentTick,
		},
	}, nil
}

func NewAcceptCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd AcceptCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, aggregate.Initial, aggregate.Evolve, decideAccept, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*DeclineCommand)(nil)

// DeclineCommand refuses the invitation (Alliance::rejectInvite).
type DeclineCommand struct {
	WorldID      uuid.UUID
	AllianceID   uuid.UUID
	InvitationID uuid.UUID
	PlayerID     uuid.UUID
	CurrentTick  int64
}

func (c DeclineCommand) CommandType() string { return "respond_to_invitation.DeclineCommand" }

func (c DeclineCommand) AggregateID() string { return c.AllianceID.String() }

func decideDecline(s aggregate.State, cmd DeclineCommand) ([]cqrs.Event, error) {
	if err := s.Alive(); err != nil {
		return nil, err
	}
	inv, ok := s.Invitations[cmd.InvitationID]
	if !ok || inv.InviteeID != cmd.PlayerID {
		return nil, ErrInvitationUnknown
	}
	return []cqrs.Event{
		&events.AllianceInvitationDeclined{
			WorldID:      cmd.WorldID,
			AllianceID:   cmd.AllianceID,
			InvitationID: cmd.InvitationID,
			PlayerID:     cmd.PlayerID,
			DeclinedByID: cmd.PlayerID,
			Tick:         cmd.CurrentTick,
		},
	}, nil
}

func NewDeclineCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd DeclineCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, aggregate.Initial, aggregate.Evolve, decideDecline, cqrs.WithStreamState(cqrs.StreamExists{}))
}
