/*
Package change_profile saves a player's profile: "Change profile" on
spieler.php?s=1 (Profile::updateProfile, Database::submitProfile).

# Aggregate

The player's stream (the one Plus activations go to); the profile as last
saved.

# Business Rules

 1. The player is the session's (side-loaded by the page): one changes
    only one's own profile.
 2. Gender is 0 (not given), 1 or 2; the location is at most 30
    characters (the form's maxlength), trimmed.
 3. The birthday is either not given (all 0) or a real date between 1900
    and the year before now; a partial one counts as not given.
 4. The descriptions are kept as typed (the pages escape them), at most
    MaxDescription characters each.
 5. Saving the same profile again records nothing.
*/
package change_profile

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// MaxDescription caps each description (the legacy had a TEXT column).
const MaxDescription = 5000

var (
	ErrGender      = errors.New("unknown gender")
	ErrLocation    = errors.New("the location is at most 30 characters")
	ErrBirthday    = errors.New("that birthday is not a date")
	ErrDescription = errors.New("the description is too long")
)

var _ cqrs.Command = (*Command)(nil)

type Command struct {
	WorldID                         uuid.UUID
	PlayerID                        uuid.UUID
	BirthYear, BirthMonth, BirthDay int
	Gender                          int
	Location                        string
	Description                     string
	Note                            string
	// Now dates the birthday check (time.Now on the page).
	Now time.Time
}

func (c Command) CommandType() string { return "change_profile.Command" }

func (c Command) AggregateID() string { return c.PlayerID.String() }

type state struct {
	profile *events.PlayerProfileChanged
}

func initialState() state { return state{} }

func evolve(s state, envelope *cqrs.Envelope) state {
	if e, ok := envelope.Event.(*events.PlayerProfileChanged); ok {
		s.profile = e
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if cmd.Gender < 0 || cmd.Gender > 2 {
		return nil, ErrGender
	}
	location := strings.TrimSpace(cmd.Location)
	if utf8.RuneCountInString(location) > 30 {
		return nil, ErrLocation
	}
	if utf8.RuneCountInString(cmd.Description) > MaxDescription || utf8.RuneCountInString(cmd.Note) > MaxDescription {
		return nil, ErrDescription
	}
	year, month, day := cmd.BirthYear, cmd.BirthMonth, cmd.BirthDay
	if year == 0 || month == 0 || day == 0 {
		year, month, day = 0, 0, 0
	} else {
		date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
		if date.Year() != year || int(date.Month()) != month || date.Day() != day || year < 1900 || year >= cmd.Now.Year() {
			return nil, ErrBirthday
		}
	}
	e := &events.PlayerProfileChanged{
		WorldID: cmd.WorldID, PlayerID: cmd.PlayerID,
		BirthYear: year, BirthMonth: month, BirthDay: day,
		Gender: cmd.Gender, Location: location,
		Description: cmd.Description, Note: cmd.Note,
	}
	if s.profile != nil && *s.profile == *e {
		return nil, nil
	}
	return []cqrs.Event{e}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.Any{}))
}
