package finish_construction

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	world, village, player, other = uuid.New(), uuid.New(), uuid.New(), uuid.New()
	fieldJob, townJob             = uuid.New(), uuid.New()
)

func apply(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func created() *events.VillageCreated {
	return &events.VillageCreated{WorldID: world, VillageID: village, PlayerID: player, Tribe: support.Roman}
}

func queued(id uuid.UUID, slot int, t support.BuildingType, toLevel int) *events.BuildingQueued {
	return &events.BuildingQueued{WorldID: world, VillageID: village, QueueID: id, BuildingType: t, Slot: slot, FromLevel: toLevel - 1, ToLevel: toLevel, DurationTicks: 600}
}

func TestFinishConstruction(t *testing.T) {
	twoJobs := []cqrs.Event{created(), queued(fieldJob, 1, support.Woodcutter, 2), queued(townJob, 20, support.Barracks, 1)}
	cmd := Command{WorldID: world, VillageID: village, PlayerID: player, Gold: 2, CurrentTick: 300}
	tests := []struct {
		name   string
		events []cqrs.Event
		cmd    Command
		err    error
		jobs   []uuid.UUID
	}{
		{"both queues at once", twoJobs, cmd, nil, []uuid.UUID{fieldJob, townJob}},
		{"one job", []cqrs.Event{created(), queued(townJob, 20, support.Barracks, 1)}, cmd, nil, []uuid.UUID{townJob}},
		{"plenty of gold", twoJobs, Command{WorldID: world, VillageID: village, PlayerID: player, Gold: 100, CurrentTick: 300}, nil, []uuid.UUID{fieldJob, townJob}},
		{"no village", nil, cmd, ErrVillageNotFound, nil},
		{"other player", twoJobs, Command{WorldID: world, VillageID: village, PlayerID: other, Gold: 2}, ErrNotVillageOwner, nil},
		{"empty queue", []cqrs.Event{created()}, cmd, ErrNothingToFinish, nil},
		{"cancelled job", []cqrs.Event{created(), queued(townJob, 20, support.Barracks, 1), &events.BuildingCancelled{WorldID: world, VillageID: village, QueueID: townJob, Slot: 20}}, cmd, ErrNothingToFinish, nil},
		{"already completed job", []cqrs.Event{created(), queued(townJob, 20, support.Barracks, 1), &events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: townJob, BuildingType: support.Barracks, Slot: 20, NewLevel: 1}}, cmd, ErrNothingToFinish, nil},
		{"only a residence queued", []cqrs.Event{created(), queued(townJob, 25, support.Residence, 1)}, cmd, ErrNothingToFinish, nil},
		{"residence skipped, field finished", []cqrs.Event{created(), queued(townJob, 25, support.Palace, 1), queued(fieldJob, 1, support.Woodcutter, 2)}, cmd, nil, []uuid.UUID{fieldJob}},
		{"too little gold", twoJobs, Command{WorldID: world, VillageID: village, PlayerID: player, Gold: 1}, ErrInsufficientGold, nil},
		{"world wonder village", []cqrs.Event{created(), &events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.WonderOfTheWorld, Slot: 30, NewLevel: 1}, queued(fieldJob, 1, support.Woodcutter, 2)}, cmd, ErrWorldWonder, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			evts, err := decide(apply(tt.events...), tt.cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err != nil {
				return
			}
			if len(evts) != len(tt.jobs)+2 {
				t.Fatalf("events = %v, want %d completions, a spend and a completion record", evts, len(tt.jobs))
			}
			for i, id := range tt.jobs {
				done := evts[i].(*events.BuildingCompleted)
				if done.QueueID != id || done.Tick != tt.cmd.CurrentTick || done.NewLevel == 0 {
					t.Errorf("completion %d = %+v", i, done)
				}
			}
			spent := evts[len(tt.jobs)].(*events.GoldSpent)
			if spent.Amount != 2 || spent.PlayerID != player || spent.VillageID != village || spent.Tick != tt.cmd.CurrentTick {
				t.Errorf("spent = %+v", spent)
			}
			record := evts[len(tt.jobs)+1].(*events.GoldCompletion)
			if len(record.QueueIDs) != len(tt.jobs) || record.GoldSpent != 2 || record.PlayerID != player {
				t.Errorf("record = %+v", record)
			}
		})
	}
}

func TestFinishedJobsLeaveTheQueue(t *testing.T) {
	evts := []cqrs.Event{created(), queued(fieldJob, 1, support.Woodcutter, 2), queued(townJob, 20, support.Barracks, 1)}
	cmd := Command{WorldID: world, VillageID: village, PlayerID: player, Gold: 4, CurrentTick: 300}
	done, err := decide(apply(evts...), cmd)
	if err != nil {
		t.Fatal(err)
	}
	s := apply(append(evts, done...)...)
	if s.slotLevels[1] != 2 || s.slotLevels[20] != 1 || s.slotTypes[20] != support.Barracks {
		t.Errorf("levels after finishing: %+v", s)
	}
	if _, err := decide(s, cmd); err != ErrNothingToFinish {
		t.Errorf("finishing again: %v", err)
	}
}
