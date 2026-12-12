package create_alliance

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/alliances/aggregate"
	"cqrs-travian/engine/support"
	"strings"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var world, alliance, player = uuid.New(), uuid.New(), uuid.New()

func TestCreateAlliance(t *testing.T) {
	ok := Command{WorldID: world, AllianceID: alliance, PlayerID: player, Name: "The Legion", Tag: "LEG", EmbassyLevel: 3, CurrentTick: 7}
	tests := []struct {
		name string
		mod  func(c *Command)
		err  error
	}{
		{"founded", func(c *Command) {}, nil},
		{"embassy 2", func(c *Command) { c.EmbassyLevel = 2 }, ErrEmbassyTooLow},
		{"no tag", func(c *Command) { c.Tag = "  " }, ErrTagEmpty},
		{"no name", func(c *Command) { c.Name = "" }, ErrNameEmpty},
		{"tag too long", func(c *Command) { c.Tag = strings.Repeat("x", 16) }, ErrTagTooLong},
		{"name too long", func(c *Command) { c.Name = strings.Repeat("x", 51) }, ErrNameTooLong},
		{"tag taken", func(c *Command) { c.TagTaken = true }, ErrTagTaken},
		{"name taken", func(c *Command) { c.NameTaken = true }, ErrNameTaken},
		{"already in an alliance", func(c *Command) { c.MemberOfAllianceID = uuid.New() }, ErrAlreadyMember},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := ok
			tt.mod(&cmd)
			evts, err := decide(aggregate.Initial(), cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err != nil {
				return
			}
			created := evts[0].(*events.AllianceCreated)
			joined := evts[1].(*events.AllianceMemberJoined)
			if created.MaxMembers != 9 || created.Tag != "LEG" || created.FounderID != player || created.Tick != 7 {
				t.Errorf("created = %+v", created)
			}
			if joined.Permissions != support.AllPermissions || joined.Title != support.FounderTitle || joined.Role != support.AllianceRoleLeader {
				t.Errorf("joined = %+v", joined)
			}
			s := aggregate.Evolve(aggregate.Evolve(aggregate.Initial(), &cqrs.Envelope{Event: created}), &cqrs.Envelope{Event: joined})
			if s.LeaderID != player || !s.Members[player].Permissions.Has(support.PermDiplomacy) {
				t.Errorf("state = %+v", s)
			}
			if _, err := decide(s, cmd); err != ErrAllianceExists {
				t.Errorf("second creation: %v", err)
			}
		})
	}
}
