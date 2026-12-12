package change_member_role

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/alliances/aggregate"
	"cqrs-travian/engine/support"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrNoPermission = aggregate.ErrNoPermission
	ErrNotMember    = aggregate.ErrNotMember
	ErrSelf         = aggregate.ErrSelf
	ErrLeader       = aggregate.ErrLeader
	ErrTitleTooLong = errors.New("the position is too long") // changepos.tpl:40 maxlength
)

var _ cqrs.Command = (*Command)(nil)

// Command gives MemberID the position Title and the permission bits
// (Alliance::changeUserPermissions; the e1..e7 checkboxes of
// changepos.tpl). The form never offers opt8, so that bit is kept as it
// is.
type Command struct {
	WorldID     uuid.UUID
	AllianceID  uuid.UUID
	PlayerID    uuid.UUID
	MemberID    uuid.UUID
	Title       string
	Permissions support.AlliancePermissions
	CurrentTick int64
}

func (c Command) CommandType() string { return "change_member_role.Command" }

func (c Command) AggregateID() string { return c.AllianceID.String() }

func decide(s aggregate.State, cmd Command) ([]cqrs.Event, error) {
	if err := s.Alive(); err != nil {
		return nil, err
	}
	if err := s.Can(cmd.PlayerID, support.PermAssignPositions); err != nil {
		return nil, err
	}
	m, ok := s.Members[cmd.MemberID]
	switch {
	case !ok:
		return nil, ErrNotMember
	case cmd.MemberID == cmd.PlayerID:
		return nil, ErrSelf
	case cmd.MemberID == s.LeaderID:
		return nil, ErrLeader
	}
	title := strings.TrimSpace(cmd.Title)
	if utf8.RuneCountInString(title) > support.MaxAllianceTitleLength {
		return nil, ErrTitleTooLong
	}
	perms := cmd.Permissions&^support.PermReserved | m.Permissions&support.PermReserved
	if perms == m.Permissions && title == m.Title {
		return nil, nil
	}
	return []cqrs.Event{
		&events.AllianceRoleChanged{
			WorldID:        cmd.WorldID,
			AllianceID:     cmd.AllianceID,
			PlayerID:       cmd.MemberID,
			OldRole:        support.AllianceRoleMember,
			NewRole:        support.AllianceRoleMember,
			ChangedBy:      cmd.PlayerID,
			OldPermissions: m.Permissions,
			NewPermissions: perms,
			OldTitle:       m.Title,
			NewTitle:       title,
			Tick:           cmd.CurrentTick,
		},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, aggregate.Initial, aggregate.Evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}
