/*
Package enlist_bot hands an account of a world to a bot player.

# Aggregate

The world's stream, where the accounts are created: which usernames
exist and which are bots.

# Business Rules

 1. The account exists in the world.
 2. The profile is one the bots can play (bots.Known).
 3. An account is enlisted once.
*/
package enlist_bot

import (
	"context"
	"errors"

	"cqrs-travian/engine/bots"
	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrNoAccount      = errors.New("no such account in this world")
	ErrUnknownProfile = errors.New("unknown bot profile")
	ErrAlreadyABot    = errors.New("the account is already a bot")
)

var _ cqrs.Command = (*Command)(nil)

type Command struct {
	WorldID  uuid.UUID
	Username string
	Profile  bots.Profile
}

func (c Command) CommandType() string { return "enlist_bot.Command" }

func (c Command) AggregateID() string { return c.WorldID.String() }

type state struct {
	accounts map[string]bool
	bots     map[string]bool
}

func initialState() state {
	return state{accounts: make(map[string]bool), bots: make(map[string]bool)}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch e := envelope.Event.(type) {
	case *events.UserAccountCreated:
		s.accounts[e.Username] = true
	case *events.BotEnlisted:
		s.bots[e.Username] = true
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.accounts[cmd.Username] {
		return nil, ErrNoAccount
	}
	if !bots.Known(cmd.Profile) {
		return nil, ErrUnknownProfile
	}
	if s.bots[cmd.Username] {
		return nil, ErrAlreadyABot
	}
	return []cqrs.Event{&events.BotEnlisted{WorldID: cmd.WorldID, Username: cmd.Username, Profile: string(cmd.Profile)}}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}
