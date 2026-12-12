package hold_celebration

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	world, village, player, other = uuid.New(), uuid.New(), uuid.New(), uuid.New()
)

func apply(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func rich(townHall int) []cqrs.Event {
	evts := []cqrs.Event{
		&events.VillageCreated{WorldID: world, VillageID: village, PlayerID: player},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Warehouse, Slot: 20, NewLevel: 20},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Granary, Slot: 21, NewLevel: 20},
		&events.ResourcesReceived{WorldID: world, VillageID: village, Amount: support.Resources{100000, 100000, 100000, 100000}},
	}
	if townHall > 0 {
		evts = append(evts, &events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.TownHall, Slot: 24, NewLevel: townHall})
	}
	return evts
}

func TestHoldCelebration(t *testing.T) {
	tests := []struct {
		name   string
		events []cqrs.Event
		cmd    Command
		err    error
	}{
		{"small", rich(1), Command{WorldID: world, VillageID: village, PlayerID: player, Type: support.SmallCelebration, CurrentTick: 10}, nil},
		{"great at level 10", rich(10), Command{WorldID: world, VillageID: village, PlayerID: player, Type: support.GreatCelebration}, nil},
		{"great at level 9", rich(9), Command{WorldID: world, VillageID: village, PlayerID: player, Type: support.GreatCelebration}, ErrTownHallTooLow},
		{"no town hall", rich(0), Command{WorldID: world, VillageID: village, PlayerID: player, Type: support.SmallCelebration}, ErrTownHallTooLow},
		{"other player", rich(1), Command{WorldID: world, VillageID: village, PlayerID: other, Type: support.SmallCelebration}, ErrNotVillageOwner},
		{"unknown type", rich(1), Command{WorldID: world, VillageID: village, PlayerID: player, Type: "huge"}, ErrInvalidCelebration},
		{"poor", []cqrs.Event{&events.VillageCreated{WorldID: world, VillageID: village, PlayerID: player}, &events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.TownHall, Slot: 24, NewLevel: 1}}, Command{WorldID: world, VillageID: village, PlayerID: player, Type: support.SmallCelebration}, ErrInsufficientResources},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			evts, err := decide(apply(tt.events...), tt.cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err == nil {
				started := evts[0].(*events.CelebrationStarted)
				want := int64(support.CelebrationDuration(tt.cmd.Type, apply(tt.events...).townHallLevel()))
				if started.EndTick != tt.cmd.CurrentTick+want || started.CulturePoints == 0 {
					t.Errorf("started = %+v, want end at +%d", started, want)
				}
			}
		})
	}
}

func TestOneCelebrationAtATimeAndCompletion(t *testing.T) {
	s := apply(rich(1)...)
	evts, err := decide(s, Command{WorldID: world, VillageID: village, PlayerID: player, Type: support.SmallCelebration})
	if err != nil {
		t.Fatal(err)
	}
	s = apply(append(rich(1), evts...)...)
	if _, err := decide(s, Command{WorldID: world, VillageID: village, PlayerID: player, Type: support.SmallCelebration}); err != ErrCelebrationInProgress {
		t.Fatalf("second celebration: %v", err)
	}
	id := evts[0].(*events.CelebrationStarted).CelebrationID
	done, err := decideComplete(s, CompleteCommand{WorldID: world, VillageID: village, CelebrationID: id})
	if err != nil || done[0].(*events.CelebrationCompleted).CulturePoints != 500 {
		t.Fatalf("complete: %v, %v", done, err)
	}
	s = evolve(s, &cqrs.Envelope{Event: done[0]})
	if again, err := decideComplete(s, CompleteCommand{WorldID: world, VillageID: village, CelebrationID: id}); err != nil || again != nil {
		t.Errorf("completed twice: %v, %v", again, err)
	}
	if _, err := decide(s, Command{WorldID: world, VillageID: village, PlayerID: player, Type: support.SmallCelebration}); err != nil {
		t.Errorf("after completion a new celebration is refused: %v", err)
	}
}

// The stock is settled to the command's tick.
func TestCelebrationStockSettlesToTheCommandTick(t *testing.T) {
	c, _ := support.CelebrationOf(support.SmallCelebration)
	s := apply(
		&events.VillageCreated{WorldID: world, VillageID: village, PlayerID: player, ResourceFieldLayout: support.ResourceFieldLayout(3)}, // 8 wood per hour
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Warehouse, Slot: 20, NewLevel: 20},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Granary, Slot: 21, NewLevel: 20},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.TownHall, Slot: 24, NewLevel: 1},
		&events.ResourcesReceived{WorldID: world, VillageID: village, Amount: support.Resources{100000, 100000, 100000, 100000}},
	)
	// Leave 8 wood short of the cost: an hour's growth covers it.
	s = evolve(s, &cqrs.Envelope{Event: &events.ResourcesConsumed{WorldID: world, VillageID: village, Amount: support.Resources{s.village.Balance[0] - c.Cost[0] + 8, 0, 0, 0}}})
	cmd := Command{WorldID: world, VillageID: village, PlayerID: player, Type: support.SmallCelebration, CurrentTick: 1800}
	if _, err := decide(s, cmd); err != ErrInsufficientResources {
		t.Fatalf("after half an hour: %v", err)
	}
	cmd.CurrentTick = 3600
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("after an hour: %v", err)
	}
	if consumed := evts[1].(*events.ResourcesConsumed); consumed.Tick != 3600 {
		t.Errorf("ResourcesConsumed.Tick = %d, want 3600", consumed.Tick)
	}
}
