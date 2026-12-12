package leave_alliance

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/alliances/aggregate"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var world, alliance, leader, member, other = uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()

func apply(evts ...cqrs.Event) aggregate.State {
	s := aggregate.Initial()
	for _, e := range evts {
		s = aggregate.Evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func withMembers(ids ...uuid.UUID) aggregate.State {
	evts := []cqrs.Event{
		&events.AllianceCreated{WorldID: world, AllianceID: alliance, FounderID: leader},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: leader, Permissions: support.AllPermissions, Title: support.FounderTitle},
	}
	for _, id := range ids {
		evts = append(evts, &events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: id})
	}
	return apply(evts...)
}

func TestMemberLeaves(t *testing.T) {
	s := withMembers(member)
	if _, err := decide(s, Command{WorldID: world, AllianceID: alliance, PlayerID: other}); err != ErrNotMember {
		t.Errorf("outsider: %v", err)
	}
	evts, err := decide(s, Command{WorldID: world, AllianceID: alliance, PlayerID: member, CurrentTick: 4})
	if err != nil || len(evts) != 1 {
		t.Fatalf("decide = %v, %v", evts, err)
	}
	left := evts[0].(*events.AllianceMemberLeft)
	if left.PlayerID != member || left.NewLeaderID != uuid.Nil {
		t.Errorf("left = %+v", left)
	}
	s = aggregate.Evolve(s, &cqrs.Envelope{Event: left})
	if s.IsMember(member) || s.LeaderID != leader {
		t.Errorf("state = %+v", s)
	}
}

func TestFounderLeaves(t *testing.T) {
	s := withMembers(member)
	tests := []struct {
		name string
		cmd  Command
		err  error
	}{
		{"no replacement", Command{WorldID: world, AllianceID: alliance, PlayerID: leader}, ErrFounderNotSelected},
		{"self", Command{WorldID: world, AllianceID: alliance, PlayerID: leader, NewFounderID: leader, NewFounderEmbassyLevel: 3}, ErrInvalidFounder},
		{"outsider", Command{WorldID: world, AllianceID: alliance, PlayerID: leader, NewFounderID: other, NewFounderEmbassyLevel: 3}, ErrInvalidFounder},
		{"embassy too low", Command{WorldID: world, AllianceID: alliance, PlayerID: leader, NewFounderID: member, NewFounderEmbassyLevel: 2}, ErrFounderEmbassy},
		{"handed over", Command{WorldID: world, AllianceID: alliance, PlayerID: leader, NewFounderID: member, NewFounderEmbassyLevel: 3}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			evts, err := decide(s, tt.cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err != nil {
				return
			}
			left := evts[0].(*events.AllianceMemberLeft)
			if left.NewLeaderID != member || len(evts) != 1 {
				t.Errorf("events = %+v", evts)
			}
			after := aggregate.Evolve(s, &cqrs.Envelope{Event: left})
			if after.LeaderID != member || after.Members[member].Permissions != support.AllPermissions || after.Members[member].Title != support.LeaderTitle {
				t.Errorf("state = %+v", after)
			}
		})
	}
}

func TestLastMemberDisbands(t *testing.T) {
	s := withMembers()
	evts, err := decide(s, Command{WorldID: world, AllianceID: alliance, PlayerID: leader, CurrentTick: 11})
	if err != nil || len(evts) != 2 {
		t.Fatalf("decide = %v, %v", evts, err)
	}
	disbanded := evts[1].(*events.AllianceDisbanded)
	if disbanded.LastMemberID != leader || disbanded.Tick != 11 {
		t.Errorf("disbanded = %+v", disbanded)
	}
	for _, e := range evts {
		s = aggregate.Evolve(s, &cqrs.Envelope{Event: e})
	}
	if _, err := decide(s, Command{WorldID: world, AllianceID: alliance, PlayerID: leader}); err != aggregate.ErrAllianceDisbanded {
		t.Errorf("after disbanding: %v", err)
	}
}

func TestMinEmbassyLevelForLeader(t *testing.T) {
	for members, want := range map[int]int{0: 3, 1: 3, 9: 3, 10: 4, 30: 10, 60: 20, 90: 20} {
		if got := support.MinEmbassyLevelForLeader(members); got != want {
			t.Errorf("MinEmbassyLevelForLeader(%d) = %d, want %d", members, got, want)
		}
	}
}
