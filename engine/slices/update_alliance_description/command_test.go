package update_alliance_description

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/alliances/aggregate"
	"cqrs-travian/engine/support"
	"strings"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var world, alliance, leader, member = uuid.New(), uuid.New(), uuid.New(), uuid.New()

func state() aggregate.State {
	s := aggregate.Initial()
	for _, e := range []cqrs.Event{
		&events.AllianceCreated{WorldID: world, AllianceID: alliance, FounderID: leader, Name: "Legion", Tag: "LEG"},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: leader, Permissions: support.AllPermissions},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: alliance, PlayerID: member},
	} {
		s = aggregate.Evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func TestDescription(t *testing.T) {
	if _, err := decide(state(), Command{WorldID: world, AllianceID: alliance, PlayerID: member, Description: "x"}); err != ErrNoPermission {
		t.Errorf("without permission: %v", err)
	}
	evts, err := decide(state(), Command{WorldID: world, AllianceID: alliance, PlayerID: leader, Description: "We come in peace", Notice: "meet at 8", CurrentTick: 3})
	if err != nil {
		t.Fatal(err)
	}
	updated := evts[0].(*events.AllianceDescriptionUpdated)
	if updated.NewDescription != "We come in peace" || updated.NewNotice != "meet at 8" || updated.OldDescription != "" || updated.ChangedBy != leader {
		t.Errorf("updated = %+v", updated)
	}
	s := aggregate.Evolve(state(), &cqrs.Envelope{Event: updated})
	if s.Description != "We come in peace" || s.Notice != "meet at 8" {
		t.Errorf("state = %+v", s)
	}
	if again, err := decide(s, Command{WorldID: world, AllianceID: alliance, PlayerID: leader, Description: "We come in peace", Notice: "meet at 8"}); err != nil || again != nil {
		t.Errorf("unchanged: %v, %v", again, err)
	}
}

func TestRename(t *testing.T) {
	ok := RenameCommand{WorldID: world, AllianceID: alliance, PlayerID: leader, Tag: "LEG2", Name: "Second Legion", CurrentTick: 4}
	tests := []struct {
		name string
		mod  func(c *RenameCommand)
		err  error
	}{
		{"renamed", func(c *RenameCommand) {}, nil},
		{"no tag", func(c *RenameCommand) { c.Tag = "" }, ErrTagEmpty},
		{"no name", func(c *RenameCommand) { c.Name = " " }, ErrNameEmpty},
		{"tag too long", func(c *RenameCommand) { c.Tag = strings.Repeat("x", 16) }, ErrTagTooLong},
		{"name too long", func(c *RenameCommand) { c.Name = strings.Repeat("x", 51) }, ErrNameTooLong},
		{"tag taken", func(c *RenameCommand) { c.TagTaken = true }, ErrTagTaken},
		{"name taken", func(c *RenameCommand) { c.NameTaken = true }, ErrNameTaken},
		{"own tag counts as free", func(c *RenameCommand) { c.Tag = "LEG"; c.TagTaken = true }, nil},
		{"without permission", func(c *RenameCommand) { c.PlayerID = member }, ErrNoPermission},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := ok
			tt.mod(&cmd)
			evts, err := decideRename(state(), cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err != nil {
				return
			}
			renamed := evts[0].(*events.AllianceRenamed)
			if renamed.OldTag != "LEG" || renamed.NewName != "Second Legion" || renamed.ChangedBy != leader {
				t.Errorf("renamed = %+v", renamed)
			}
			s := aggregate.Evolve(state(), &cqrs.Envelope{Event: renamed})
			if s.Name != "Second Legion" {
				t.Errorf("state = %+v", s)
			}
		})
	}
	if again, err := decideRename(state(), RenameCommand{WorldID: world, AllianceID: alliance, PlayerID: leader, Tag: "LEG", Name: "Legion"}); err != nil || again != nil {
		t.Errorf("unchanged: %v, %v", again, err)
	}
}
