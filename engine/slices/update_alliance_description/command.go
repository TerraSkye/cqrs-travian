package update_alliance_description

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
	ErrTagEmpty     = errors.New("tag empty")            // ATAG_EMPTY (en.php:70)
	ErrNameEmpty    = errors.New("name empty")           // ANAME_EMPTY (en.php:71)
	ErrTagTaken     = errors.New("tag taken")            // ATAG_EXIST (en.php:72)
	ErrNameTaken    = errors.New("name taken")           // ANAME_EXIST (en.php:73)
	ErrTagTooLong   = errors.New("the tag is too long")  // changename.tpl:19 maxlength
	ErrNameTooLong  = errors.New("the name is too long") // changename.tpl:25 maxlength
)

var _ cqrs.Command = (*Command)(nil)

// Command sets the alliance's description (be1, shown to everyone) and
// notice (be2, the internal text) as allidesc.tpl submits them
// (Alliance::updateAlliProfile).
type Command struct {
	WorldID     uuid.UUID
	AllianceID  uuid.UUID
	PlayerID    uuid.UUID
	Description string
	Notice      string
	CurrentTick int64
}

func (c Command) CommandType() string { return "update_alliance_description.Command" }

func (c Command) AggregateID() string { return c.AllianceID.String() }

func decide(s aggregate.State, cmd Command) ([]cqrs.Event, error) {
	if err := s.Alive(); err != nil {
		return nil, err
	}
	if err := s.Can(cmd.PlayerID, support.PermEditDescription); err != nil {
		return nil, err
	}
	if cmd.Description == s.Description && cmd.Notice == s.Notice {
		return nil, nil
	}
	return []cqrs.Event{
		&events.AllianceDescriptionUpdated{
			WorldID:        cmd.WorldID,
			AllianceID:     cmd.AllianceID,
			OldDescription: s.Description,
			NewDescription: cmd.Description,
			OldNotice:      s.Notice,
			NewNotice:      cmd.Notice,
			ChangedBy:      cmd.PlayerID,
			Tick:           cmd.CurrentTick,
		},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, aggregate.Initial, aggregate.Evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*RenameCommand)(nil)

// RenameCommand changes the tag and the name (Alliance::changeAliName).
// TagTaken and NameTaken are side-loaded from the alliances read model
// for the new values (Database::aExist), ignoring the alliance's own.
type RenameCommand struct {
	WorldID     uuid.UUID
	AllianceID  uuid.UUID
	PlayerID    uuid.UUID
	Tag         string
	Name        string
	TagTaken    bool
	NameTaken   bool
	CurrentTick int64
}

func (c RenameCommand) CommandType() string { return "update_alliance_description.RenameCommand" }

func (c RenameCommand) AggregateID() string { return c.AllianceID.String() }

func decideRename(s aggregate.State, cmd RenameCommand) ([]cqrs.Event, error) {
	if err := s.Alive(); err != nil {
		return nil, err
	}
	tag, name := strings.TrimSpace(cmd.Tag), strings.TrimSpace(cmd.Name)
	switch {
	case tag == "":
		return nil, ErrTagEmpty
	case name == "":
		return nil, ErrNameEmpty
	case utf8.RuneCountInString(tag) > support.MaxAllianceTagLength:
		return nil, ErrTagTooLong
	case utf8.RuneCountInString(name) > support.MaxAllianceNameLength:
		return nil, ErrNameTooLong
	case tag != s.Tag && cmd.TagTaken:
		return nil, ErrTagTaken
	case name != s.Name && cmd.NameTaken:
		return nil, ErrNameTaken
	}
	if err := s.Can(cmd.PlayerID, support.PermEditDescription); err != nil {
		return nil, err
	}
	if tag == s.Tag && name == s.Name {
		return nil, nil
	}
	return []cqrs.Event{
		&events.AllianceRenamed{
			WorldID:    cmd.WorldID,
			AllianceID: cmd.AllianceID,
			OldName:    s.Name,
			NewName:    name,
			OldTag:     s.Tag,
			NewTag:     tag,
			ChangedBy:  cmd.PlayerID,
			Tick:       cmd.CurrentTick,
		},
	}, nil
}

func NewRenameCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd RenameCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, aggregate.Initial, aggregate.Evolve, decideRename, cqrs.WithStreamState(cqrs.StreamExists{}))
}
