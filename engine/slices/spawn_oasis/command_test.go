package spawn_oasis

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func TestSpawnOasis(t *testing.T) {
	wid, oid := uuid.New(), uuid.New()
	cmd := Command{WorldID: wid, OasisID: oid, TileID: 77, X: 3, Y: -4, Layout: 1, Speed: 10, Animals: support.Troops{support.WildBoar: 7, support.Wolf: 0}, CurrentTick: 500}
	evts, err := decide(initialState(), cmd)
	if err != nil {
		t.Fatal(err)
	}
	spawned := evts[0].(*events.OasisAnimalsSpawned)
	if spawned.OasisID != oid || spawned.TileID != 77 || spawned.X != 3 || spawned.Y != -4 || spawned.Layout != 1 || spawned.Speed != 10 || spawned.Tick != 500 {
		t.Errorf("spawned = %+v", spawned)
	}
	if spawned.Animals[support.WildBoar] != 7 || len(spawned.Animals) != 1 {
		t.Errorf("animals = %v", spawned.Animals)
	}
	// Idempotent.
	s := evolve(initialState(), &cqrs.Envelope{Event: spawned})
	if again, err := decide(s, cmd); err != nil || again != nil {
		t.Errorf("spawned twice: %v %v", again, err)
	}
}

func TestSpawnOasisGuards(t *testing.T) {
	tests := []struct {
		name string
		cmd  Command
		err  error
	}{
		{"village layout", Command{Layout: 0, Animals: support.Troops{support.Rat: 1}}, ErrInvalidLayout},
		{"layout above 12", Command{Layout: 13, Animals: support.Troops{support.Rat: 1}}, ErrInvalidLayout},
		{"no animals", Command{Layout: 4}, ErrNoAnimals},
		{"only player units", Command{Layout: 4, Animals: support.Troops{support.Legionnaire: 5}}, ErrNoAnimals},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := decide(initialState(), tt.cmd); err != tt.err {
				t.Errorf("decide = %v, want %v", err, tt.err)
			}
		})
	}
}
