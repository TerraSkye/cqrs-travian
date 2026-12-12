package kick_member

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/alliances/aggregate"
	"cqrs-travian/engine/support"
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
		&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: officer, Permissions: support.PermKick},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: member},
	} {
		s = aggregate.Evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func TestKick(t *testing.T) {
	tests := []struct {
		name string
		cmd  Command
		err  error
	}{
		{"kicked", Command{WorldID: world, AllianceID: alliance, PlayerID: officer, MemberID: member, CurrentTick: 2}, nil},
		{"without permission", Command{WorldID: world, AllianceID: alliance, PlayerID: member, MemberID: officer}, ErrNoPermission},
		{"outsider", Command{WorldID: world, AllianceID: alliance, PlayerID: officer, MemberID: outsider}, ErrNotMember},
		{"self", Command{WorldID: world, AllianceID: alliance, PlayerID: officer, MemberID: officer}, ErrSelf},
		{"leader without successor", Command{WorldID: world, AllianceID: alliance, PlayerID: officer, MemberID: leader}, ErrNoSuccessor},
		{"leader with outsider successor", Command{WorldID: world, AllianceID: alliance, PlayerID: officer, MemberID: leader, SuccessorID: outsider}, ErrNoSuccessor},
		{"leader kicked", Command{WorldID: world, AllianceID: alliance, PlayerID: officer, MemberID: leader, SuccessorID: member}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := state()
			evts, err := decide(s, tt.cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err != nil {
				return
			}
			kicked := evts[0].(*events.AllianceMemberKicked)
			if kicked.PlayerID != tt.cmd.MemberID || kicked.KickedByID != officer {
				t.Errorf("kicked = %+v", kicked)
			}
			s = aggregate.Evolve(s, &cqrs.Envelope{Event: kicked})
			if s.IsMember(tt.cmd.MemberID) {
				t.Error("still a member")
			}
			if tt.cmd.MemberID == leader {
				if kicked.NewLeaderID != member || s.LeaderID != member || s.Members[member].Permissions != support.AllPermissions {
					t.Errorf("succession: %+v, state %+v", kicked, s)
				}
			} else if s.LeaderID != leader {
				t.Errorf("leader changed to %v", s.LeaderID)
			}
		})
	}
}
