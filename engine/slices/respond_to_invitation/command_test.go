package respond_to_invitation

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/alliances/aggregate"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var world, alliance, leader, invitee, invitation = uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()

func apply(evts ...cqrs.Event) aggregate.State {
	s := aggregate.Initial()
	for _, e := range evts {
		s = aggregate.Evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func invited() aggregate.State {
	return apply(
		&events.AllianceCreated{WorldID: world, AllianceID: alliance, FounderID: leader},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: leader, Permissions: support.AllPermissions},
		&events.AllianceInvitationSent{WorldID: world, AllianceID: alliance, InvitationID: invitation, InviterID: leader, InviteeID: invitee},
	)
}

func TestAccept(t *testing.T) {
	ok := AcceptCommand{WorldID: world, AllianceID: alliance, InvitationID: invitation, PlayerID: invitee, EmbassyLevel: 1, MaxMembers: 9, CurrentTick: 5}
	tests := []struct {
		name string
		mod  func(c *AcceptCommand)
		err  error
	}{
		{"joined", func(c *AcceptCommand) {}, nil},
		{"someone else's invitation", func(c *AcceptCommand) { c.PlayerID = uuid.New() }, ErrInvitationUnknown},
		{"unknown invitation", func(c *AcceptCommand) { c.InvitationID = uuid.New() }, ErrInvitationUnknown},
		{"already in an alliance", func(c *AcceptCommand) { c.MemberOfAllianceID = uuid.New() }, ErrAlreadyMember},
		{"no embassy", func(c *AcceptCommand) { c.EmbassyLevel = 0 }, ErrEmbassyTooLow},
		{"full", func(c *AcceptCommand) { c.MaxMembers = 1 }, ErrAllianceFull},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := ok
			tt.mod(&cmd)
			evts, err := decideAccept(invited(), cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err != nil {
				return
			}
			joined := evts[1].(*events.AllianceMemberJoined)
			if joined.PlayerID != invitee || joined.Permissions != 0 || joined.Title != "" || joined.Role != support.AllianceRoleMember {
				t.Errorf("joined = %+v", joined)
			}
			s := invited()
			for _, e := range evts {
				s = aggregate.Evolve(s, &cqrs.Envelope{Event: e})
			}
			if !s.IsMember(invitee) || len(s.Invitations) != 0 {
				t.Errorf("state = %+v", s)
			}
			if _, err := decideAccept(s, cmd); err != ErrInvitationUnknown {
				t.Errorf("accepted twice: %v", err)
			}
		})
	}
}

func TestDecline(t *testing.T) {
	if _, err := decideDecline(invited(), DeclineCommand{WorldID: world, AllianceID: alliance, InvitationID: invitation, PlayerID: uuid.New()}); err != ErrInvitationUnknown {
		t.Errorf("someone else: %v", err)
	}
	evts, err := decideDecline(invited(), DeclineCommand{WorldID: world, AllianceID: alliance, InvitationID: invitation, PlayerID: invitee})
	if err != nil {
		t.Fatal(err)
	}
	declined := evts[0].(*events.AllianceInvitationDeclined)
	if declined.Withdrawn || declined.PlayerID != invitee || declined.DeclinedByID != invitee {
		t.Errorf("declined = %+v", declined)
	}
	if _, err := decideDecline(aggregate.Evolve(invited(), &cqrs.Envelope{Event: declined}), DeclineCommand{WorldID: world, AllianceID: alliance, InvitationID: invitation, PlayerID: invitee}); err != ErrInvitationUnknown {
		t.Errorf("declined twice: %v", err)
	}
}
