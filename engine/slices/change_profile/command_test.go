package change_profile

import (
	"errors"
	"testing"
	"time"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var now = time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)

func TestChangingTheProfile(t *testing.T) {
	cmd := Command{PlayerID: uuid.New(), BirthYear: 1990, BirthMonth: 2, BirthDay: 28, Gender: 2, Location: "  Utrecht ", Description: "hello\nworld", Note: "[b]x[/b]", Now: now}
	evts, err := decide(initialState(), cmd)
	if err != nil {
		t.Fatal(err)
	}
	e := evts[0].(*events.PlayerProfileChanged)
	if e.Location != "Utrecht" || e.BirthDay != 28 || e.Gender != 2 || e.Description != "hello\nworld" {
		t.Errorf("event %+v", e)
	}
	s := evolve(initialState(), &cqrs.Envelope{Event: e})
	if again, _ := decide(s, cmd); again != nil {
		t.Errorf("the same profile saved twice")
	}
	// A partial birthday is no birthday.
	cmd.BirthDay = 0
	evts, _ = decide(s, cmd)
	if e := evts[0].(*events.PlayerProfileChanged); e.BirthYear != 0 || e.BirthMonth != 0 {
		t.Errorf("partial birthday kept: %+v", e)
	}
}

func TestProfileRules(t *testing.T) {
	long := make([]rune, MaxDescription+1)
	for i := range long {
		long[i] = 'x'
	}
	for name, c := range map[string]struct {
		cmd  Command
		want error
	}{
		"gender":         {Command{Gender: 3, Now: now}, ErrGender},
		"location":       {Command{Location: "0123456789012345678901234567890", Now: now}, ErrLocation},
		"30 February":    {Command{BirthYear: 1990, BirthMonth: 2, BirthDay: 30, Now: now}, ErrBirthday},
		"born this year": {Command{BirthYear: 2026, BirthMonth: 1, BirthDay: 1, Now: now}, ErrBirthday},
		"description":    {Command{Description: string(long), Now: now}, ErrDescription},
	} {
		if _, err := decide(initialState(), c.cmd); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
