package create_alliance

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
	ErrAllianceExists = errors.New("alliance already exists")
	ErrTagEmpty       = errors.New("tag empty")                                  // ATAG_EMPTY (en.php:70)
	ErrNameEmpty      = errors.New("name empty")                                 // ANAME_EMPTY (en.php:71)
	ErrTagTaken       = errors.New("tag taken")                                  // ATAG_EXIST (en.php:72)
	ErrNameTaken      = errors.New("name taken")                                 // ANAME_EXIST (en.php:73)
	ErrTagTooLong     = errors.New("the tag is too long")                        // 18_create.tpl:11 maxlength
	ErrNameTooLong    = errors.New("the name is too long")                       // 18_create.tpl:18 maxlength
	ErrAlreadyMember  = aggregate.ErrAlreadyMember                               // ALREADY_ALLY_MEMBER (en.php:74)
	ErrEmbassyTooLow  = errors.New("you must have a level 3 or greater embassy") // ALLY_TOO_LOW (en.php:75)
)

var _ cqrs.Command = (*Command)(nil)

// Command founds an alliance with the player as its leader. AllianceID
// names the new stream, so the caller generates it. Side-loaded by the
// page: EmbassyLevel of the active village (Building::getTypeLevel(18)),
// MemberOfAllianceID from player_alliance (uuid.Nil when none), TagTaken
// and NameTaken from the alliances read model (Database::aExist), and
// CurrentTick.
type Command struct {
	WorldID            uuid.UUID
	AllianceID         uuid.UUID
	PlayerID           uuid.UUID
	Name               string
	Tag                string
	EmbassyLevel       int
	MemberOfAllianceID uuid.UUID
	TagTaken           bool
	NameTaken          bool
	CurrentTick        int64
}

func (c Command) CommandType() string { return "create_alliance.Command" }

func (c Command) AggregateID() string { return c.AllianceID.String() }

// Clean trims a tag or name as the form submits it.
func Clean(s string) string { return strings.TrimSpace(s) }

func decide(s aggregate.State, cmd Command) ([]cqrs.Event, error) {
	if s.Exists {
		return nil, ErrAllianceExists
	}
	tag, name := Clean(cmd.Tag), Clean(cmd.Name)
	switch {
	case tag == "":
		return nil, ErrTagEmpty
	case name == "":
		return nil, ErrNameEmpty
	case utf8.RuneCountInString(tag) > support.MaxAllianceTagLength:
		return nil, ErrTagTooLong
	case utf8.RuneCountInString(name) > support.MaxAllianceNameLength:
		return nil, ErrNameTooLong
	case cmd.TagTaken:
		return nil, ErrTagTaken
	case cmd.NameTaken:
		return nil, ErrNameTaken
	case cmd.MemberOfAllianceID != uuid.Nil:
		return nil, ErrAlreadyMember
	case cmd.EmbassyLevel < support.EmbassyLevelToFound:
		return nil, ErrEmbassyTooLow
	}
	return []cqrs.Event{
		&events.AllianceCreated{
			WorldID:    cmd.WorldID,
			AllianceID: cmd.AllianceID,
			FounderID:  cmd.PlayerID,
			Name:       name,
			Tag:        tag,
			MaxMembers: support.AllianceCapacity(cmd.EmbassyLevel),
			Tick:       cmd.CurrentTick,
		},
		&events.AllianceMemberJoined{
			WorldID:     cmd.WorldID,
			AllianceID:  cmd.AllianceID,
			PlayerID:    cmd.PlayerID,
			Role:        support.AllianceRoleLeader,
			Permissions: support.AllPermissions,
			Title:       support.FounderTitle,
			Tick:        cmd.CurrentTick,
		},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, aggregate.Initial, aggregate.Evolve, decide, cqrs.WithStreamState(cqrs.NoStream{}))
}
