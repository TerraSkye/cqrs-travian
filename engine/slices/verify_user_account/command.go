package verify_user_account

import (
	"context"
	"cqrs-travian/engine/events"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrAccountNotFound     = errors.New("account not found")
	ErrNoVerificationToken = errors.New("no verification token generated")
	ErrInvalidToken        = errors.New("invalid verification token")
	ErrAlreadyVerified     = errors.New("account already verified")
)

var _ cqrs.Command = (*Command)(nil)

type Command struct {
	WorldID  uuid.UUID
	Username string
	Token    string
}

func (c Command) CommandType() string { return "verify_user_account.Command" }

func (c Command) AggregateID() string {
	return c.WorldID.String()
}

type state struct {
	accounts map[string]accountState // username -> state
}

type accountState struct {
	exists   bool
	token    string
	verified bool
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
		s.accounts[event.Username] = acc
		return s

	case *events.UserAccountVerificationTokenCreated:
		acc := s.accounts[event.Username]
		acc.token = event.Token
		s.accounts[event.Username] = acc
		return s

	case *events.UserAccountVerified:
		acc := s.accounts[event.Username]
		acc.verified = true
		s.accounts[event.Username] = acc
		return s
	}

	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	acc, exists := s.accounts[cmd.Username]

	// Check account exists
	if !exists || !acc.exists {
		return nil, ErrAccountNotFound
	}

	// Check verification token was generated
	if acc.token == "" {
		return nil, ErrNoVerificationToken
	}

	// Check not already verified
	if acc.verified {
		return nil, ErrAlreadyVerified
	}

	// Validate token
	if acc.token != cmd.Token {
		return nil, ErrInvalidToken
	}

	return []cqrs.Event{
		&events.UserAccountVerified{
			WorldID:  cmd.WorldID,
			Username: cmd.Username,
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
