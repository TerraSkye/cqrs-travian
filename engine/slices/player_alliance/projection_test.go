package player_alliance

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func TestMembership(t *testing.T) {
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	world, alliance, leader, member := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	handle := func(evts ...cqrs.Event) {
		t.Helper()
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
	handle(
		&events.AllianceCreated{WorldID: world, AllianceID: alliance, FounderID: leader},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: leader, Permissions: support.AllPermissions, Title: support.FounderTitle},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: member},
	)
	rm, err := HandleQuery(t.Context(), Query{PlayerID: leader})
	if err != nil || !rm.Member || rm.AllianceID != alliance || !rm.IsLeader || rm.Permissions != support.AllPermissions || rm.Title != support.FounderTitle {
		t.Fatalf("leader = %+v, %v", rm, err)
	}
	if rm, _ := HandleQuery(t.Context(), Query{PlayerID: member}); !rm.Member || rm.IsLeader || rm.Permissions != 0 {
		t.Errorf("member = %+v", rm)
	}
	if rm, _ := HandleQuery(t.Context(), Query{PlayerID: uuid.New()}); rm.Member || rm.AllianceID != uuid.Nil {
		t.Errorf("stranger = %+v", rm)
	}

	handle(&events.AllianceRoleChanged{WorldID: world, AllianceID: alliance, PlayerID: member, NewPermissions: support.PermKick, NewTitle: "Bouncer"})
	if rm, _ := HandleQuery(t.Context(), Query{PlayerID: member}); !rm.Permissions.Has(support.PermKick) || rm.Title != "Bouncer" {
		t.Errorf("after role change = %+v", rm)
	}

	handle(&events.AllianceMemberLeft{WorldID: world, AllianceID: alliance, PlayerID: leader, NewLeaderID: member})
	if rm, _ := HandleQuery(t.Context(), Query{PlayerID: leader}); rm.Member {
		t.Errorf("left but still a member: %+v", rm)
	}
	if rm, _ := HandleQuery(t.Context(), Query{PlayerID: member}); !rm.IsLeader || rm.Permissions != support.AllPermissions || rm.Title != support.LeaderTitle {
		t.Errorf("new leader = %+v", rm)
	}

	handle(&events.AllianceMemberKicked{WorldID: world, AllianceID: alliance, PlayerID: member, KickedByID: leader})
	if rm, _ := HandleQuery(t.Context(), Query{PlayerID: member}); rm.Member {
		t.Errorf("kicked but still a member: %+v", rm)
	}
	handle(&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: member}, &events.WorldEnded{WorldID: world})
	if rm, _ := HandleQuery(t.Context(), Query{PlayerID: member}); rm.Member {
		t.Errorf("world ended but still a member: %+v", rm)
	}
}
