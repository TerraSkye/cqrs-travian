package invite_to_alliance

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/alliances/aggregate"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var world, alliance, leader, recruiter, member, outsider = uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()

func apply(evts ...cqrs.Event) aggregate.State {
	s := aggregate.Initial()
	for _, e := range evts {
		s = aggregate.Evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func founded() []cqrs.Event {
	return []cqrs.Event{
		&events.AllianceCreated{WorldID: world, AllianceID: alliance, FounderID: leader, Name: "Legion", Tag: "LEG"},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: leader, Permissions: support.AllPermissions, Title: support.FounderTitle},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: recruiter, Permissions: support.PermInvite},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: member},
	}
}

func TestInvite(t *testing.T) {
	ok := Command{WorldID: world, AllianceID: alliance, InviterID: recruiter, InvitationID: uuid.New(), InviteeName: "new", InviteeID: outsider, CurrentTick: 3}
	pending := append(founded(), &events.AllianceInvitationSent{WorldID: world, AllianceID: alliance, InvitationID: uuid.New(), InviterID: leader, InviteeID: outsider})
	tests := []struct {
		name   string
		events []cqrs.Event
		mod    func(c *Command)
		err    error
	}{
		{"invited", founded(), func(c *Command) {}, nil},
		{"no alliance", nil, func(c *Command) {}, aggregate.ErrAllianceNotFound},
		{"without permission", founded(), func(c *Command) { c.InviterID = member }, ErrNoPermission},
		{"not a member", founded(), func(c *Command) { c.InviterID = outsider }, aggregate.ErrNotMember},
		{"empty name", founded(), func(c *Command) { c.InviteeName = "" }, ErrNameEmpty},
		{"unknown player", founded(), func(c *Command) { c.InviteeID = uuid.Nil }, ErrNoSuchPlayer},
		{"self", founded(), func(c *Command) { c.InviteeID = recruiter }, ErrSelf},
		{"already invited", pending, func(c *Command) {}, ErrAlreadyInvited},
		{"already a member", founded(), func(c *Command) { c.InviteeID = member }, ErrAlreadyInThisOne},
		{"in another alliance", founded(), func(c *Command) { c.InviteeAllianceID = uuid.New() }, ErrAlreadyInAnother},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := ok
			tt.mod(&cmd)
			evts, err := decide(apply(tt.events...), cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err == nil {
				sent := evts[0].(*events.AllianceInvitationSent)
				if sent.InviteeID != outsider || sent.InviterID != recruiter || sent.SentTick != 3 {
					t.Errorf("sent = %+v", sent)
				}
			}
		})
	}
}

func TestWithdraw(t *testing.T) {
	id := uuid.New()
	s := apply(append(founded(), &events.AllianceInvitationSent{WorldID: world, AllianceID: alliance, InvitationID: id, InviterID: leader, InviteeID: outsider})...)
	if _, err := decideWithdraw(s, WithdrawCommand{WorldID: world, AllianceID: alliance, PlayerID: member, InvitationID: id}); err != ErrNoPermission {
		t.Errorf("without permission: %v", err)
	}
	if _, err := decideWithdraw(s, WithdrawCommand{WorldID: world, AllianceID: alliance, PlayerID: recruiter, InvitationID: uuid.New()}); err != ErrInvitationUnknown {
		t.Errorf("unknown invitation: %v", err)
	}
	evts, err := decideWithdraw(s, WithdrawCommand{WorldID: world, AllianceID: alliance, PlayerID: recruiter, InvitationID: id, CurrentTick: 9})
	if err != nil {
		t.Fatal(err)
	}
	declined := evts[0].(*events.AllianceInvitationDeclined)
	if !declined.Withdrawn || declined.PlayerID != outsider || declined.DeclinedByID != recruiter {
		t.Errorf("declined = %+v", declined)
	}
	s = aggregate.Evolve(s, &cqrs.Envelope{Event: declined})
	if _, pending := s.PendingInvitationFor(outsider); pending {
		t.Error("invitation still pending")
	}
}
