package trusted_login

import (
	"context"
	"cqrs-travian/engine/events"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrAccountNotVerified = errors.New("account not verified")
)

var _ cqrs.Command = (*TrustedCommand)(nil)

// TrustedCommand logs in a player whose identity has already been verified
// by a trusted external provider (e.g. Discord OAuth), so no password check
// is performed — only that the account exists and is verified. The caller
// (e.g. discord_auth) is responsible for resolving Username from the
// trusted identity (e.g. via FindAccountByEmailQuery) before dispatching,
// and for side-loading a fresh SessionID (see EVENTMODELING.md "Randomness
// as Side-Loaded Command Value").
type TrustedCommand struct {
	WorldID   uuid.UUID
	Username  string
	SessionID uuid.UUID
}

func (c TrustedCommand) CommandType() string { return "trusted_login.TrustedCommand" }

func (c TrustedCommand) AggregateID() string {
	return c.WorldID.String()
}

type accountState struct {
	exists   bool
	password string
	verified bool
}

type state struct {
	accounts map[string]accountState // username -> state
}

func initialState() state {
	return state{
		accounts: make(map[string]accountState),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.UserAccountCreated:
		acc := s.accounts[event.Username]
		acc.exists = true
		acc.password = event.Password
		s.accounts[event.Username] = acc

	case *events.UserAccountVerified:
		acc := s.accounts[event.Username]
		acc.verified = true
		s.accounts[event.Username] = acc
	}
	return s
}

func decide(s state, cmd TrustedCommand) ([]cqrs.Event, error) {
	acc, exists := s.accounts[cmd.Username]
	if !exists || !acc.exists {
		return nil, ErrInvalidCredentials
	}
	if !acc.verified {
		return nil, ErrAccountNotVerified
	}

	return []cqrs.Event{
		&events.PlayerLoggedIn{
			WorldID:   cmd.WorldID,
			SessionID: cmd.SessionID,
			Username:  cmd.Username,
		},
	}, nil
}

func NewTrustedCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd TrustedCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(
		eventStore,
		initialState,
		evolve,
		decide,
		cqrs.WithStreamState(cqrs.StreamExists{}))
}
