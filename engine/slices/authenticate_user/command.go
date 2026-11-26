package authenticate_user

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

var _ cqrs.Command = (*Command)(nil)

type Command struct {
	WorldID   uuid.UUID
	Username  string
	SessionID uuid.UUID
	Password  string
}

func (c Command) CommandType() string { return "authenticate_user.Command" }

func (c Command) AggregateID() string {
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

// decide checks credentials against the account created for this world.
//
// Non-existent username and wrong password both return the same
// ErrInvalidCredentials to avoid a username-enumeration oracle. Account
// existence is only distinguished from "not verified yet" once the
// credentials themselves have already matched.
func decide(s state, cmd Command) ([]cqrs.Event, error) {
	acc, exists := s.accounts[cmd.Username]
	if !exists || !acc.exists || acc.password != cmd.Password {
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

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(
		eventStore,
		initialState,
		evolve,
		decide,
		cqrs.WithStreamState(cqrs.StreamExists{}))
}
