package resource_production

import (
	"context"
	"cqrs-travian/engine/data"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// SecondsPerTick defines how many real seconds each game tick represents.
// At 3600 (one hour), each tick produces exactly the hourly production rate.
const SecondsPerTick = 3600

type villageState struct {
	worldID     uuid.UUID
	fieldTypes  [18]support.BuildingType // slot 1-18 → building type (0 = unassigned)
	fieldLevels [18]int                  // slot 1-18 → current level
}

func (v *villageState) productionPerTick() support.Resources {
	var rate support.Resources
	for i := 0; i < 18; i++ {
		prod := data.ResourceFieldProduction(v.fieldLevels[i]) * SecondsPerTick / 3600
		switch v.fieldTypes[i] {
		case support.Woodcutter:
			rate[0] += prod
		case support.ClayPit:
			rate[1] += prod
		case support.IronMine:
			rate[2] += prod
		case support.Cropland:
			rate[3] += prod
		}
	}
	return rate
}

type automation struct {
	handler  func(ctx context.Context, cmd Command) (cqrs.AppendResult, error)
	mu       sync.RWMutex
	villages map[uuid.UUID]*villageState
}

// NewProcessor returns an EventGroupProcessor that tracks all villages and dispatches
// ProduceResources commands on every Tick event.
func NewProcessor(store cqrs.EventStore) *cqrs.EventGroupProcessor {
	a := &automation{
		handler:  NewCommandHandler(store),
		villages: make(map[uuid.UUID]*villageState),
	}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(a.onVillageCreated),
		cqrs.OnEvent(a.onBuildingCompleted),
		cqrs.OnEvent(a.onTick),
	)
}

func (a *automation) onVillageCreated(ctx context.Context, event *events.VillageCreated) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.villages[event.VillageID] = &villageState{
		worldID:    event.WorldID,
		fieldTypes: event.ResourceFieldLayout,
	}
	return nil
}

func (a *automation) onBuildingCompleted(ctx context.Context, event *events.BuildingCompleted) error {
	if event.Slot < 1 || event.Slot > 18 {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	v, ok := a.villages[event.VillageID]
	if !ok {
		return nil
	}
	idx := event.Slot - 1
	v.fieldTypes[idx] = event.BuildingType
	v.fieldLevels[idx] = event.NewLevel
	return nil
}

func (a *automation) onTick(ctx context.Context, event *events.Tick) error {
	// Snapshot villages under read lock to avoid holding it during I/O
	a.mu.RLock()
	type entry struct {
		id   uuid.UUID
		snap villageState
	}
	entries := make([]entry, 0, len(a.villages))
	for id, v := range a.villages {
		entries = append(entries, entry{id: id, snap: *v})
	}
	a.mu.RUnlock()

	for _, e := range entries {
		amount := e.snap.productionPerTick()
		if _, err := a.handler(ctx, Command{
			WorldID:   e.snap.worldID,
			VillageID: e.id,
			Amount:    amount,
			TickCount: event.TickCount,
		}); err != nil {
			return err
		}
	}
	return nil
}
