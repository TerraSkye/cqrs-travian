package change_member_role

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/alliances/aggregate"
	"cqrs-travian/engine/support"
	"strings"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var world, alliance, leader, officer, member, outsider = uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()

func state() aggregate.State {
	s := aggregate.Initial()
	for _, e := range []cqrs.Event{
		&events.AllianceCreated{WorldID: world, AllianceID: alliance, FounderID: leader},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: leader, Permissions: support.AllPermissions},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: officer, Permissions: support.PermAssignPositions},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: member, Permissions: support.PermReserved},
	} {
		s = aggregate.Evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func TestChangeRole(t *testing.T) {
	ok := Command{WorldID: world, AllianceID: alliance, PlayerID: officer, MemberID: member, Title: "Diplomat", Permissions: support.PermDiplomacy | support.PermInvite, CurrentTick: 6}
	tests := []struct {
		name string
		mod  func(c *Command)
		err  error
	}{
		{"assigned", func(c *Command) {}, nil},
		{"without permission", func(c *Command) { c.PlayerID = member; c.MemberID = officer }, ErrNoPermission},
		{"outsider", func(c *Command) { c.MemberID = outsider }, ErrNotMember},
		{"self", func(c *Command) { c.MemberID = officer }, ErrSelf},
		{"leader", func(c *Command) { c.MemberID = leader }, ErrLeader},
		{"title too long", func(c *Command) { c.Title = strings.Repeat("x", 51) }, ErrTitleTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := ok
			tt.mod(&cmd)
			s := state()
			evts, err := decide(s, cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err != nil {
				return
			}
			changed := evts[0].(*events.AllianceRoleChanged)
			want := support.PermDiplomacy | support.PermInvite | support.PermReserved
			if changed.NewPermissions != want || changed.NewTitle != "Diplomat" || changed.OldPermissions != support.PermReserved || changed.ChangedBy != officer {
				t.Errorf("changed = %+v", changed)
			}
			s = aggregate.Evolve(s, &cqrs.Envelope{Event: changed})
			if s.Members[member].Title != "Diplomat" || s.Can(member, support.PermDiplomacy) != nil || s.Can(member, support.PermKick) == nil {
				t.Errorf("state = %+v", s.Members[member])
			}
			if again, err := decide(s, cmd); err != nil || again != nil {
				t.Errorf("unchanged form: %v, %v", again, err)
			}
		})
	}
}
