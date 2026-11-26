package create_user_account

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"errors"
	"regexp"
	"strings"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

const (
	MinUsernameLength = 3
	MaxUsernameLength = 20
	MinPasswordLength = 2
)

var (
	ErrUsernameAlreadyExists = errors.New("username already exists")
	ErrEmailAlreadyExists    = errors.New("email already exists")
	ErrInvalidUsername       = errors.New("username must be 3-20 alphanumeric characters or underscores")
	ErrInvalidEmail          = errors.New("invalid email format")
	ErrPasswordTooShort      = errors.New("password must be at least 8 characters")
	ErrInvalidTribe          = errors.New("invalid tribe selection")
	ErrInvalidQuadrant       = errors.New("invalid quadrant selection")
)

var (
	usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
	emailRegex    = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
)

var _ cqrs.Command = (*Command)(nil)

type Command struct {
	WorldID    uuid.UUID
	Username   string
	Email      string
	Password   string
	Tribe      support.Tribe
	Quadrant   world.Quadrant
	AutoVerify bool // skip email verification (e.g. Discord SSO)
}

func (c Command) CommandType() string { return "create_user_account.Command" }

func (c Command) AggregateID() string {
	return c.WorldID.String()
}

type state struct {
	usernames map[string]bool
	emails    map[string]bool
}

func initialState() state {
	return state{
		usernames: make(map[string]bool),
		emails:    make(map[string]bool),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.UserAccountCreated:
		s.usernames[strings.ToLower(event.Username)] = true
		s.emails[strings.ToLower(event.Email)] = true
		return s
	}

	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	username := strings.ToLower(cmd.Username)
	email := strings.ToLower(cmd.Email)

	// Validate username format
	if len(cmd.Username) < MinUsernameLength || len(cmd.Username) > MaxUsernameLength {
		return nil, ErrInvalidUsername
	}
	if !usernameRegex.MatchString(cmd.Username) {
		return nil, ErrInvalidUsername
	}

	// Validate email format
	if !emailRegex.MatchString(cmd.Email) {
		return nil, ErrInvalidEmail
	}

	// Validate password length
	if len(cmd.Password) < MinPasswordLength {
		return nil, ErrPasswordTooShort
	}

	// Validate tribe
	if !isValidTribe(cmd.Tribe) {
		return nil, ErrInvalidTribe
	}

	// Validate quadrant
	if !cmd.Quadrant.IsValid() {
		return nil, ErrInvalidQuadrant
	}

	// Check username uniqueness
	if s.usernames[username] {
		return nil, ErrUsernameAlreadyExists
	}

	// Check email uniqueness
	if s.emails[email] {
		return nil, ErrEmailAlreadyExists
	}

	created := &events.UserAccountCreated{
		WorldID:  cmd.WorldID,
		Username: cmd.Username,
		Email:    cmd.Email,
		Password: cmd.Password,
		Tribe:    cmd.Tribe,
		Quadrant: cmd.Quadrant,
	}

	if cmd.AutoVerify {
		return []cqrs.Event{
			created,
			&events.UserAccountVerified{
				WorldID:  cmd.WorldID,
				Username: cmd.Username,
			},
		}, nil
	}

	token := uuid.New().String()
	return []cqrs.Event{
		created,
		&events.UserAccountVerificationTokenCreated{
			WorldID:  cmd.WorldID,
			Username: cmd.Username,
			Email:    cmd.Email,
			Token:    token,
		},
	}, nil
}

func isValidTribe(t support.Tribe) bool {
	switch t {
	case support.Roman, support.Gual, support.Teutons:
		return true
	default:
		return false
	}
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(
		eventStore,
		initialState,
		evolve,
		decide,
		cqrs.WithStreamState(cqrs.StreamExists{}))
}
