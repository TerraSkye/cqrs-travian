package finish_construction

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrVillageNotFound  = errors.New("village not found")
	ErrNotVillageOwner  = errors.New("player does not own this village")
	ErrNothingToFinish  = errors.New("no construction order can be finished")
	ErrInsufficientGold = errors.New("too little gold")
	ErrWorldWonder      = errors.New("a village with a Wonder of the World cannot finish constructions for gold")
)

var _ cqrs.Command = (*Command)(nil)

// Command completes every building job in the village's queue at once for
// gold. Gold is the player's balance from the gold_balance read model,
// side-loaded: the village's stream does not hold the player's gold.
type Command struct {
	WorldID     uuid.UUID
	VillageID   uuid.UUID
	PlayerID    uuid.UUID
	Gold        int
	CurrentTick int64
}

func (c Command) CommandType() string { return "finish_construction.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type job struct {
	queueID      uuid.UUID
	slot         int
	buildingType support.BuildingType
	toLevel      int
}

type state struct {
	villageExists bool
	playerID      uuid.UUID
	queue         []job // in the order queued
	slotTypes     map[int]support.BuildingType
	slotLevels    map[int]int
}

func initialState() state {
	return state{slotTypes: make(map[int]support.BuildingType), slotLevels: make(map[int]int)}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.playerID = event.PlayerID
	case *events.BuildingQueued:
		s.queue = append(s.queue, job{queueID: event.QueueID, slot: event.Slot, buildingType: event.BuildingType, toLevel: event.ToLevel})
	case *events.BuildingCompleted:
		s.remove(event.QueueID)
		s.slotTypes[event.Slot] = event.BuildingType
		s.slotLevels[event.Slot] = event.NewLevel
	case *events.BuildingCancelled:
		s.remove(event.QueueID)
	case *events.BuildingRescheduled:
		for i := range s.queue {
			if s.queue[i].queueID == event.QueueID {
				s.queue[i].toLevel = event.ToLevel
			}
		}
	case *events.BuildingDemolished:
		s.lower(event.Slot, event.ToLevel)
	case *events.BuildingDestroyed:
		s.lower(event.Slot, event.ToLevel)
	}
	return s
}

func (s *state) remove(queueID uuid.UUID) {
	kept := s.queue[:0]
	for _, j := range s.queue {
		if j.queueID != queueID {
			kept = append(kept, j)
		}
	}
	s.queue = kept
}

func (s *state) lower(slot, level int) {
	s.slotLevels[slot] = level
	if level == 0 {
		delete(s.slotTypes, slot)
	}
}

func (s state) hasWorldWonder() bool {
	for _, t := range s.slotTypes {
		if t == support.WonderOfTheWorld {
			return true
		}
	}
	return false
}

// finishable reports whether gold completes a job of this type:
// Building::finishAll skips the Residence, the Palace and the Wonder of
// the World.
func finishable(t support.BuildingType) bool {
	return t != support.Residence && t != support.Palace && t != support.WonderOfTheWorld
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}
	if s.hasWorldWonder() {
		return nil, ErrWorldWonder
	}
	var jobs []job
	for _, j := range s.queue {
		if finishable(j.buildingType) {
			jobs = append(jobs, j)
		}
	}
	if len(jobs) == 0 {
		return nil, ErrNothingToFinish
	}
	if cmd.Gold < support.FinishConstructionPrice {
		return nil, ErrInsufficientGold
	}
	var evts []cqrs.Event
	var queueIDs []uuid.UUID
	for _, j := range jobs {
		evts = append(evts, &events.BuildingCompleted{
			WorldID:      cmd.WorldID,
			VillageID:    cmd.VillageID,
			QueueID:      j.queueID,
			BuildingType: j.buildingType,
			Slot:         j.slot,
			NewLevel:     j.toLevel,
			Tick:         cmd.CurrentTick,
		})
		queueIDs = append(queueIDs, j.queueID)
	}
	return append(evts,
		&events.GoldSpent{
			WorldID:   cmd.WorldID,
			PlayerID:  cmd.PlayerID,
			VillageID: cmd.VillageID,
			Amount:    support.FinishConstructionPrice,
			Purpose:   "Finish construction",
			Tick:      cmd.CurrentTick,
		},
		&events.GoldCompletion{
			WorldID:   cmd.WorldID,
			VillageID: cmd.VillageID,
			PlayerID:  cmd.PlayerID,
			QueueIDs:  queueIDs,
			GoldSpent: support.FinishConstructionPrice,
			Tick:      cmd.CurrentTick,
		},
	), nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}
