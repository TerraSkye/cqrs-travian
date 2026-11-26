package join_world

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrAccountNotFound      = errors.New("account not found")
	ErrAccountNotVerified   = errors.New("account not verified")
	ErrAlreadyJoined        = errors.New("account already joined this world")
	ErrNoSpawnLocationFound = errors.New("no available spawn location in quadrant")
)

var _ cqrs.Command = (*Command)(nil)

type Command struct {
	WorldID    uuid.UUID
	PlayerID   uuid.UUID
	VillageID  uuid.UUID
	Username   string
	Coordinate world.Coordinate
}

func (c Command) CommandType() string { return "join_world.Command" }

func (c Command) AggregateID() string {
	return c.WorldID.String()
}

type accountState struct {
	exists   bool
	verified bool
	tribe    support.Tribe
}

type state struct {
	exists        bool
	accounts      map[string]accountState       // username -> state
	joinedPlayers map[string]struct{}           // username -> joined
	occupiedTiles map[world.Coordinate]struct{} // coord -> occupied
	currentTick   int64                         // current game tick
	gameStartTick int64                         // tick when game started
}

func initialState() state {
	return state{
		accounts:      make(map[string]accountState),
		joinedPlayers: make(map[string]struct{}),
		occupiedTiles: make(map[world.Coordinate]struct{}),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.WorldCreated:
		s.exists = true
		return s

	case *events.Tick:
		s.currentTick = +event.TickCount
		return s

	case *events.UserAccountCreated:
		acc := s.accounts[event.Username]
		acc.exists = true
		acc.tribe = event.Tribe
		s.accounts[event.Username] = acc
		return s

	case *events.UserAccountVerified:
		acc := s.accounts[event.Username]
		acc.verified = true
		s.accounts[event.Username] = acc
		return s

	case *events.PlayerJoinedWorld:
		s.joinedPlayers[event.Username] = struct{}{}
		s.occupiedTiles[event.Coordinate] = struct{}{}
		return s

	case *events.VillageFounded:
		s.occupiedTiles[event.Coordinate] = struct{}{}
		return s
	}

	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	// Check account exists
	acc, exists := s.accounts[cmd.Username]
	if !exists || !acc.exists {
		return nil, ErrAccountNotFound
	}

	// Check account is verified
	if !acc.verified {
		return nil, ErrAccountNotVerified
	}

	// Check not already joined
	if _, ok := s.joinedPlayers[cmd.Username]; ok {
		return nil, ErrAlreadyJoined
	}

	if _, isOccupied := s.occupiedTiles[cmd.Coordinate]; isOccupied {
		return nil, ErrNoSpawnLocationFound
	}

	// The capital village is created in its own stream, by the village_creation
	// processor, once the player has joined.
	return []cqrs.Event{
		&events.PlayerJoinedWorld{
			WorldID:    cmd.WorldID,
			PlayerID:   cmd.PlayerID,
			VillageID:  cmd.VillageID,
			Username:   cmd.Username,
			Tribe:      acc.tribe,
			Coordinate: cmd.Coordinate,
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
