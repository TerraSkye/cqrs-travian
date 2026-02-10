package join_world

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"errors"
	"math/rand"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

const (
	AllowedLayoutID = 3 // "4-4-4-6" layout

	// Spawn radius configuration
	TicksPerExpansion = 5   // How many ticks before radius grows
	WorldSpeed        = 1.0 // Multiplier for radius growth rate
	MinSpawnRadius    = 1   // Minimum spawn radius (for game start)
)

var (
	ErrAccountNotFound      = errors.New("account not found")
	ErrAccountNotVerified   = errors.New("account not verified")
	ErrAlreadyJoined        = errors.New("account already joined this world")
	ErrNoSpawnLocationFound = errors.New("no available spawn location in quadrant")
)

// coord represents a simple x,y coordinate for map keys
type coord struct {
	X, Y int
}

var _ cqrs.Command = (*Command)(nil)

type Command struct {
	WorldID  uuid.UUID
	PlayerID uuid.UUID
	Username string
}

func (c Command) AggregateID() string {
	return c.WorldID.String()
}

type accountState struct {
	exists   bool
	verified bool
	tribe    support.Tribe
	quadrant support.Quadrant
}

type state struct {
	world         world.World
	seed          rand.Source
	accounts      map[string]accountState // username -> state
	joinedPlayers map[string]struct{}     // username -> joined
	occupiedTiles map[coord]struct{}      // coord -> occupied
	currentTick   int64                   // current game tick
	gameStartTick int64                   // tick when game started
}

var initalState = state{
	world:         nil,
	accounts:      make(map[string]accountState),
	joinedPlayers: make(map[string]struct{}),
	occupiedTiles: make(map[coord]struct{}),
	currentTick:   0,
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.WorldCreated:
		seed := rand.NewSource(event.Seed)
		s.world = world.NewWorld(seed, event.MapSize)
		s.seed = seed
		return s

	case *events.Tick:
		s.currentTick = +event.TickCount
		return s

	case *events.UserAccountCreated:
		acc := s.accounts[event.Username]
		acc.exists = true
		acc.tribe = event.Tribe
		acc.quadrant = event.Quadrant
		s.accounts[event.Username] = acc
		return s

	case *events.UserAccountVerified:
		acc := s.accounts[event.Username]
		acc.verified = true
		s.accounts[event.Username] = acc
		return s

	case *events.PlayerJoinedWorld:
		s.joinedPlayers[event.Username] = struct{}{}
		return s

	case *events.VillageCreated:
		c := coord{X: event.Coordinate.X(), Y: event.Coordinate.Y()}
		s.occupiedTiles[c] = struct{}{}
		return s

	case *events.VillageFounded:
		c := coord{X: event.Coordinate.X(), Y: event.Coordinate.Y()}
		s.occupiedTiles[c] = struct{}{}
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

	// Find spawn location in the account's chosen quadrant
	spawnCoordinate, found := findFirstAvailableTile(s, acc.quadrant)
	if !found {
		return nil, ErrNoSpawnLocationFound
	}

	// Generate village ID
	villageID := uuid.New()

	return []cqrs.Event{
		&events.PlayerJoinedWorld{
			WorldID:    cmd.WorldID,
			PlayerID:   cmd.PlayerID,
			Username:   cmd.Username,
			Tribe:      acc.tribe,
			Coordinate: spawnCoordinate,
		},
		&events.VillageCreated{
			WorldID:    cmd.WorldID,
			PlayerID:   cmd.PlayerID,
			VillageID:  villageID,
			Name:       cmd.Username + "'s village",
			Coordinate: spawnCoordinate,
			Tribe:      acc.tribe,
			IsCapital:  true,
		},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(
		eventStore,
		initalState,
		evolve,
		decide,
		cqrs.WithStreamState(cqrs.StreamExists{}))
}
