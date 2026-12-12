package spawn_oasis

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrInvalidLayout = errors.New("not an oasis layout")
	ErrNoAnimals     = errors.New("an oasis spawns with animals")
)

var _ cqrs.Command = (*Command)(nil)

// Command spawns the oasis OasisID of WorldID at TileID (X|Y) with
// Animals, side-loaded by the caller (support.InitialOasisAnimals), at
// CurrentTick; Layout is the tile's (world.Tile LayoutID) and Speed the
// world's.
type Command struct {
	WorldID     uuid.UUID
	OasisID     uuid.UUID
	TileID      int
	X, Y        int
	Layout      uint64
	Speed       int
	Animals     support.Troops
	CurrentTick int64
}

func (c Command) CommandType() string { return "spawn_oasis.Command" }

func (c Command) AggregateID() string { return c.OasisID.String() }

type state struct {
	spawned bool
}

func initialState() state { return state{} }

func evolve(s state, envelope *cqrs.Envelope) state {
	switch envelope.Event.(type) {
	case *events.OasisAnimalsSpawned:
		s.spawned = true
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if s.spawned {
		return nil, nil
	}
	if cmd.Layout < 1 || cmd.Layout > 12 {
		return nil, ErrInvalidLayout
	}
	animals := make(support.Troops)
	for tt, n := range cmd.Animals {
		if n > 0 && support.IsNature(tt) {
			animals[tt] = n
		}
	}
	if len(animals) == 0 {
		return nil, ErrNoAnimals
	}
	return []cqrs.Event{&events.OasisAnimalsSpawned{
		WorldID: cmd.WorldID,
		OasisID: cmd.OasisID,
		Animals: animals,
		TileID:  cmd.TileID,
		X:       cmd.X,
		Y:       cmd.Y,
		Layout:  cmd.Layout,
		Speed:   max(cmd.Speed, 1),
		Tick:    cmd.CurrentTick,
	}}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.Any{}))
}
