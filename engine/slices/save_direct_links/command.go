/*
Package save_direct_links saves a player's direct links: the links table
on spieler.php?s=2 (Templates/Profile/preference.tpl), shown beside the
content by links.tpl.

# Aggregate

The player's stream: the Plus activations (PlusAccountActivated) and the
links as last saved.

# Business Rules

 1. The player is the session's (side-loaded by the page).
 2. Adding or changing a link needs a running Plus account at
    CurrentTick (the form's inputs were disabled without one); removing
    links does not (preference.tpl's delete link worked regardless).
 3. A row needs a name and a target, trimmed; one without either is
    dropped (preference.tpl skipped half-filled rows). The name is at
    most 30 characters, the target 255, the position 0..999 (the
    inputs' maxlength).
 4. A target is a page of the game (a relative link) or a web page
    (http, https); other schemes (javascript:, data:) are refused.
 5. The list is kept by position (stable for equal positions), at most
    MaxLinks.
 6. Saving the same list again records nothing.
*/
package save_direct_links

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// MaxLinks caps the list (the legacy table had no limit).
const MaxLinks = 50

var (
	ErrNoPlus       = errors.New("direct links need a Plus account")
	ErrName         = errors.New("a link name is at most 30 characters")
	ErrURL          = errors.New("a link target is at most 255 characters")
	ErrScheme       = errors.New("a link target is a page of the game or a web page (http, https)")
	ErrPosition     = errors.New("a link number is 0 to 999")
	ErrTooManyLinks = errors.New("too many links")
)

var _ cqrs.Command = (*Command)(nil)

type Command struct {
	WorldID     uuid.UUID
	PlayerID    uuid.UUID
	Links       []events.DirectLink
	CurrentTick int64
}

func (c Command) CommandType() string { return "save_direct_links.Command" }

func (c Command) AggregateID() string { return c.PlayerID.String() }

type state struct {
	plusUntil int64
	links     []events.DirectLink
}

func initialState() state { return state{} }

func evolve(s state, envelope *cqrs.Envelope) state {
	switch e := envelope.Event.(type) {
	case *events.PlusAccountActivated:
		if e.Feature == "" || e.Feature == support.PlusAccount {
			s.plusUntil = e.ExpiresTick
		}
	case *events.DirectLinksSaved:
		s.links = e.Links
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	var links []events.DirectLink
	for _, l := range cmd.Links {
		l.Name, l.URL = strings.TrimSpace(l.Name), strings.TrimSpace(l.URL)
		if l.Name == "" || l.URL == "" {
			continue
		}
		switch {
		case utf8.RuneCountInString(l.Name) > 30:
			return nil, ErrName
		case utf8.RuneCountInString(l.URL) > 255:
			return nil, ErrURL
		case l.Pos < 0 || l.Pos > 999:
			return nil, ErrPosition
		case !safe(l.URL):
			return nil, ErrScheme
		}
		links = append(links, l)
	}
	if len(links) > MaxLinks {
		return nil, ErrTooManyLinks
	}
	slices.SortStableFunc(links, func(a, b events.DirectLink) int { return a.Pos - b.Pos })
	if slices.Equal(links, s.links) {
		return nil, nil
	}
	if s.plusUntil <= cmd.CurrentTick {
		for _, l := range links {
			if !slices.Contains(s.links, l) {
				return nil, ErrNoPlus
			}
		}
	}
	return []cqrs.Event{&events.DirectLinksSaved{WorldID: cmd.WorldID, PlayerID: cmd.PlayerID, Links: links}}, nil
}

// safe reports whether target is relative or an http(s) URL; the "*"
// that opens it in a new window is not part of it.
func safe(target string) bool {
	u, err := url.Parse(strings.TrimSuffix(target, "*"))
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "", "http", "https":
		return true
	}
	return false
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.Any{}))
}
