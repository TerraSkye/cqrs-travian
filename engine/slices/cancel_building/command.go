package cancel_building

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrVillageNotFound   = errors.New("village not found")
	ErrNotVillageOwner   = errors.New("player does not own this village")
	ErrQueueItemNotFound = errors.New("queue item not found")
)

var _ cqrs.Command = (*Command)(nil)

// Command cancels the queued job; the refund is dated CurrentTick, the
// world's tick side-loaded by the caller.
type Command struct {
	WorldID     uuid.UUID
	VillageID   uuid.UUID
	PlayerID    uuid.UUID
	QueueID     uuid.UUID
	CurrentTick int64
}

func (c Command) CommandType() string { return "cancel_building.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type queuedItem struct {
	Slot          int
	BuildingType  support.BuildingType
	FromLevel     int
	ToLevel       int
	Cost          support.Resources
	DurationTicks int64
	WaitsFor      uuid.UUID // the job ahead in the waiting loop
}

type state struct {
	villageExists bool
	playerID      uuid.UUID
	pending       map[uuid.UUID]queuedItem
}

func initialState() state {
	return state{
		pending: make(map[uuid.UUID]queuedItem),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.playerID = event.PlayerID

	case *events.VillageConquered:
		s.playerID = event.NewOwnerID

	case *events.BuildingQueued:
		s.pending[event.QueueID] = queuedItem{
			Slot:          event.Slot,
			BuildingType:  event.BuildingType,
			FromLevel:     event.FromLevel,
			ToLevel:       event.ToLevel,
			Cost:          event.Cost,
			DurationTicks: event.DurationTicks,
			WaitsFor:      event.WaitsFor,
		}
	case *events.BuildingRescheduled:
		if item, ok := s.pending[event.QueueID]; ok {
			item.FromLevel, item.ToLevel, item.DurationTicks, item.WaitsFor = event.FromLevel, event.ToLevel, event.DurationTicks, uuid.Nil
			s.pending[event.QueueID] = item
		}

	case *events.BuildingCompleted:
		delete(s.pending, event.QueueID)

	case *events.BuildingCancelled:
		delete(s.pending, event.QueueID)
	}
	return s
}

// decide implements the T3.6 build cancellation rule (verified, see EVENTMODELING.md):
//   - toLevel == 1 (new construction): 100% refund, slot cleared (wasNewBuilding: true)
//   - toLevel  > 1 (upgrade):           75% refund, building reverts to toLevel-1 (wasNewBuilding: false)
//
// The refund is a flat percentage of the original cost — NOT time-based, NOT
// level-difference-based. Cancellation is allowed at any time before completion.
func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}

	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}

	item, ok := s.pending[cmd.QueueID]

	if !ok {
		return nil, ErrQueueItemNotFound
	}

	// The job waiting for this one in the Plus waiting loop moves up and
	// starts now (Database::removeBuilding); on the same slot it builds
	// this job's level instead, in this job's time, and the building
	// stays.
	var waiting *events.BuildingRescheduled
	for id, w := range s.pending {
		if w.WaitsFor != cmd.QueueID {
			continue
		}
		waiting = &events.BuildingRescheduled{
			WorldID: cmd.WorldID, VillageID: cmd.VillageID, QueueID: id, Slot: w.Slot,
			FromLevel: w.FromLevel, ToLevel: w.ToLevel, StartTick: cmd.CurrentTick, DurationTicks: w.DurationTicks,
		}
		if w.Slot == item.Slot {
			waiting.FromLevel, waiting.ToLevel, waiting.DurationTicks = item.FromLevel, item.ToLevel, item.DurationTicks
		}
	}
	refundRate := 0.75
	if item.ToLevel == 1 {
		refundRate = 1.0
	}
	wasNewBuilding := item.ToLevel == 1 && (waiting == nil || waiting.Slot != item.Slot)

	var refunded support.Resources
	for i := range item.Cost {
		refunded[i] = int64(float64(item.Cost[i]) * refundRate)
	}

	evts := []cqrs.Event{
		&events.BuildingCancelled{
			WorldID:           cmd.WorldID,
			VillageID:         cmd.VillageID,
			QueueID:           cmd.QueueID,
			BuildingType:      item.BuildingType,
			Slot:              item.Slot,
			ToLevel:           item.ToLevel,
			RefundedResources: refunded,
			RefundRate:        refundRate,
			WasNewBuilding:    wasNewBuilding,
		},
		&events.ResourcesReceived{
			WorldID:   cmd.WorldID,
			VillageID: cmd.VillageID,
			Amount:    refunded,
			Source:    "building_cancelled",
			Tick:      cmd.CurrentTick,
		},
	}
	if waiting != nil {
		evts = append(evts, waiting)
	}
	return evts, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(
		eventStore,
		initialState,
		evolve,
		decide,
		cqrs.WithStreamState(cqrs.StreamExists{}))
}
