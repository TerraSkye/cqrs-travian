package complete_building

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// secondsPerTick mirrors resource_production: one tick = one hour of game time.
const secondsPerTick = 3600

type pendingBuilding struct {
	queueID      uuid.UUID
	worldID      uuid.UUID
	slot         int
	buildingType support.BuildingType
	newLevel     int
	endTick      int64 // tick at which construction finishes
}

// villageQueues holds at most one pending job per queue track.
// Slots 1-18 are resource fields (fieldJob); slots 19-40 are buildings (buildingJob).
type villageQueues struct {
	fieldJob    *pendingBuilding
	buildingJob *pendingBuilding
}

type automation struct {
	handler     func(ctx context.Context, cmd Command) (cqrs.AppendResult, error)
	mu          sync.Mutex
	currentTick int64
	villages    map[uuid.UUID]*villageQueues
}

// NewProcessor returns an EventGroupProcessor that tracks queued buildings and
// dispatches CompleteBuilding commands when a building's timer expires on Tick.
func NewProcessor(store cqrs.EventStore) *cqrs.EventGroupProcessor {
	a := &automation{
		handler:  NewCommandHandler(store),
		villages: make(map[uuid.UUID]*villageQueues),
	}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(a.onVillageCreated),
		cqrs.OnEvent(a.onBuildingQueued),
		cqrs.OnEvent(a.onBuildingCompleted),
		cqrs.OnEvent(a.onBuildingCancelled),
		cqrs.OnEvent(a.onTick),
	)
}

func (a *automation) onVillageCreated(_ context.Context, event *events.VillageCreated) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.villages[event.VillageID] = &villageQueues{}
	return nil
}

func (a *automation) onBuildingQueued(_ context.Context, event *events.BuildingQueued) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	v, ok := a.villages[event.VillageID]
	if !ok {
		return nil
	}
	job := &pendingBuilding{
		queueID:      event.QueueID,
		worldID:      event.WorldID,
		slot:         event.Slot,
		buildingType: event.BuildingType,
		newLevel:     event.ToLevel,
		endTick:      a.currentTick + ceilDiv(event.DurationTicks, secondsPerTick),
	}
	if event.Slot <= 18 {
		v.fieldJob = job
	} else {
		v.buildingJob = job
	}
	return nil
}

func (a *automation) onBuildingCompleted(_ context.Context, event *events.BuildingCompleted) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	v, ok := a.villages[event.VillageID]
	if !ok {
		return nil
	}
	if event.Slot <= 18 {
		if v.fieldJob != nil && v.fieldJob.queueID == event.QueueID {
			v.fieldJob = nil
		}
	} else {
		if v.buildingJob != nil && v.buildingJob.queueID == event.QueueID {
			v.buildingJob = nil
		}
	}
	return nil
}

func (a *automation) onBuildingCancelled(_ context.Context, event *events.BuildingCancelled) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	v, ok := a.villages[event.VillageID]
	if !ok {
		return nil
	}
	if event.Slot <= 18 {
		if v.fieldJob != nil && v.fieldJob.queueID == event.QueueID {
			v.fieldJob = nil
		}
	} else {
		if v.buildingJob != nil && v.buildingJob.queueID == event.QueueID {
			v.buildingJob = nil
		}
	}
	return nil
}

func (a *automation) onTick(ctx context.Context, event *events.Tick) error {
	// Snapshot ready jobs under the lock; dispatch outside it to avoid holding it during I/O.
	a.mu.Lock()
	a.currentTick = event.TickCount
	type entry struct {
		villageID uuid.UUID
		job       pendingBuilding
	}
	var ready []entry
	for vid, v := range a.villages {
		if v.fieldJob != nil && v.fieldJob.endTick <= event.TickCount {
			ready = append(ready, entry{villageID: vid, job: *v.fieldJob})
		}
		if v.buildingJob != nil && v.buildingJob.endTick <= event.TickCount {
			ready = append(ready, entry{villageID: vid, job: *v.buildingJob})
		}
	}
	a.mu.Unlock()

	for _, e := range ready {
		if _, err := a.handler(ctx, Command{
			WorldID:      e.job.worldID,
			VillageID:    e.villageID,
			QueueID:      e.job.queueID,
			BuildingType: e.job.buildingType,
			Slot:         e.job.slot,
			NewLevel:     e.job.newLevel,
		}); err != nil {
			return err
		}
	}
	return nil
}

// ceilDiv returns ceil(a/b). Returns 0 for a <= 0 (instantaneous or no-op builds).
func ceilDiv(a, b int64) int64 {
	if a <= 0 {
		return 0
	}
	return (a + b - 1) / b
}
