package villages_due_production

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/projection"
)

// ProjectionName names the projection that keeps this todo list up to date.
const ProjectionName = "villages_due_production"

// MinProductionInterval is the least number of ticks between two payouts
// of a village, so that a fast-growing village does not record an event
// every second.
const MinProductionInterval = 60

// Village is a village with the production it has made so far.
// MaxSlot is the last building slot; slots 1-18 are the resource fields.
const MaxSlot = 40

type Village struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	Types           [MaxSlot + 1]support.BuildingType // slot → building type (0 = empty); index 0 unused
	Levels          [MaxSlot + 1]int                  // slot → current level
	ProducedThrough int64                             // last tick the village produced for
	Carry           support.Resources                 // resource-seconds earned since, not yet paid
	CurrentTick     int64                             // the world's tick when the item was claimed
	Speed           int                               // the world's speed multiplier
}

// Population is how many people the village's buildings house; they eat
// that much crop per hour (Village::calculateProduction subtracts pop).
func (v Village) Population() int64 {
	pop := 0
	for slot := 1; slot <= MaxSlot; slot++ {
		if v.Types[slot] != 0 {
			pop += support.Population(v.Types[slot], v.Levels[slot])
		}
	}
	return int64(pop)
}

// HourlyRate is what the village produces per hour: the resource fields'
// output raised by the processing buildings (Sawmill, Brickyard, Iron
// Foundry, Grain Mill, Bakery), with the crop net of what the population
// eats. Troop upkeep is
// not counted yet. A village that eats more than it grows has a negative
// crop rate.
func (v Village) HourlyRate() support.Resources {
	var rate support.Resources
	for slot := 1; slot <= 18; slot++ {
		prod := support.ResourceFieldProduction(v.Levels[slot])
		switch v.Types[slot] {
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
	rate = support.ApplyProductionBonuses(rate, func(t support.BuildingType) float64 {
		return support.ProductionBonusPercent(t, v.TypeLevel(t))
	})
	rate[3] -= v.Population()
	return rate
}

// TypeLevel is the highest level of buildingType in the village.
func (v Village) TypeLevel(buildingType support.BuildingType) int {
	level := 0
	for slot := 1; slot <= MaxSlot; slot++ {
		if v.Types[slot] == buildingType && v.Levels[slot] > level {
			level = v.Levels[slot]
		}
	}
	return level
}

// Rate is what the village produces per real hour: the hourly rate at the
// world's speed (legacy production × SPEED).
func (v Village) Rate() support.Resources {
	rate := v.HourlyRate()
	for i := range rate {
		rate[i] *= int64(max(v.Speed, 1))
	}
	return rate
}

// Due reports whether the village should record production at tick: at
// least MinProductionInterval ticks have passed and some resource has a
// whole unit to pay (or lose).
func (v Village) Due(tick int64) bool {
	elapsed := tick - v.ProducedThrough
	if elapsed < MinProductionInterval {
		return false
	}
	for i, rate := range v.Rate() {
		if total := v.Carry[i] + rate*elapsed*support.SecondsPerTick; total >= support.SecondsPerHour || total < 0 {
			return true
		}
	}
	return false
}

// TodoList lists every village: a village is due for production once its
// world has ticked past the last tick it produced for.
type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[uuid.UUID, Village]
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[uuid.UUID, Village]()}
}

// NewProjection keeps list up to date.
func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onVillageCreated),
		cqrs.OnEvent(list.onBuildingCompleted),
		cqrs.OnEvent(list.onBuildingDemolished),
		cqrs.OnEvent(list.onBuildingDestroyed),
		cqrs.OnEvent(list.onResourcesProduced),
		cqrs.OnEvent(list.onTick),
		cqrs.OnEvent(list.onWorldEnded),
	)
	return projection.Definition{
		Name:       ProjectionName,
		Handler:    processor,
		EventTypes: processor.StreamFilter(),
		Reset:      list.Reset,
	}
}

// Reset empties the list so the projection can be rebuilt from the log.
func (l *TodoList) Reset(context.Context) error {
	l.ticks.Reset()
	l.todo.Reset()
	return nil
}

// Claim leases the villages that have production to record, each with
// the tick to produce through. A village without production is never due.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Village], error) {
	claimed, err := l.todo.Claim(ctx, req, func(v Village) bool {
		return v.Due(l.ticks.Get(v.WorldID))
	})
	for i := range claimed {
		claimed[i].Item.CurrentTick = l.ticks.Get(claimed[i].Item.WorldID)
	}
	return claimed, err
}

func (l *TodoList) onVillageCreated(ctx context.Context, event *events.VillageCreated) error {
	v := Village{
		WorldID:         event.WorldID,
		VillageID:       event.VillageID,
		ProducedThrough: l.ticks.Get(event.WorldID),
		Speed:           max(event.SpeedMultiplier, 1),
	}
	for i, t := range event.ResourceFieldLayout {
		v.Types[i+1] = t
	}
	l.todo.Put(ctx, event.VillageID, v)
	return nil
}

func (l *TodoList) onBuildingCompleted(ctx context.Context, event *events.BuildingCompleted) error {
	l.setLevel(ctx, event.VillageID, event.Slot, event.BuildingType, event.NewLevel)
	return nil
}

func (l *TodoList) onBuildingDemolished(ctx context.Context, event *events.BuildingDemolished) error {
	l.setLevel(ctx, event.VillageID, event.Slot, event.BuildingType, event.ToLevel)
	return nil
}

func (l *TodoList) onBuildingDestroyed(ctx context.Context, event *events.BuildingDestroyed) error {
	l.setLevel(ctx, event.VillageID, event.Slot, event.BuildingType, event.ToLevel)
	return nil
}

// setLevel records a slot's building and level; a town building at level
// 0 is gone, a resource field stays at level 0.
func (l *TodoList) setLevel(ctx context.Context, villageID uuid.UUID, slot int, buildingType support.BuildingType, level int) {
	if slot < 1 || slot > MaxSlot {
		return
	}
	l.todo.Update(ctx, villageID, func(v *Village) {
		v.Types[slot] = buildingType
		v.Levels[slot] = level
		if level == 0 && slot > 18 {
			v.Types[slot] = 0
		}
	})
}

func (l *TodoList) onResourcesProduced(ctx context.Context, event *events.ResourcesProduced) error {
	l.todo.Update(ctx, event.VillageID, func(v *Village) {
		if event.TickCount > v.ProducedThrough {
			v.ProducedThrough = event.TickCount
			v.Carry = event.Carry
		}
	})
	return nil
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.ticks.Delete(event.WorldID)
	l.todo.DeleteWhere(func(item Village) bool { return item.WorldID == event.WorldID })
	return nil
}
