// Package starving_villages is a todo list: every village with its
// balance sheet (economy.Village), due while it is Starving at the
// world's current tick with its owner's Plus crop bonus: the granary
// empty, less crop grown than eaten, troops to feed. The starvation
// processor works it off with starve_troops, whose TroopsStarved settles
// what the village owed, so the village is not due again until it has
// eaten beyond its granary once more.
package starving_villages

import (
	"context"
	"sync"

	"cqrs-travian/engine/economy"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/plus_features"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "starving_villages"

// Village is a village on the list; ProductionBonus and CurrentTick are
// filled when it is claimed.
type Village struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	PlayerID        uuid.UUID
	Economy         economy.Village
	ProductionBonus [4]int
	CurrentTick     int64
}

type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[uuid.UUID, Village]

	mu   sync.Mutex
	plus map[uuid.UUID]map[support.PlusFeature]int64 // player → feature → until
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[uuid.UUID, Village](), plus: make(map[uuid.UUID]map[support.PlusFeature]int64)}
}

func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onVillageCreated),
		cqrs.OnEvent(func(ctx context.Context, e *events.VillageConquered) error {
			list.todo.Update(ctx, e.VillageID, func(v *Village) { v.PlayerID = e.NewOwnerID })
			return list.apply(ctx, e.VillageID, e)
		}),
		on(list, func(e *events.BattleResolved) uuid.UUID { return e.DefenderVillage }),
		on(list, func(e *events.BuildingCompleted) uuid.UUID { return e.VillageID }),
		on(list, func(e *events.BuildingDemolished) uuid.UUID { return e.VillageID }),
		on(list, func(e *events.BuildingDestroyed) uuid.UUID { return e.VillageID }),
		on(list, func(e *events.WallDamaged) uuid.UUID { return e.VillageID }),
		on(list, func(e *events.ResourcesConsumed) uuid.UUID { return e.VillageID }),
		on(list, func(e *events.ResourcesReceived) uuid.UUID { return e.VillageID }),
		on(list, func(e *events.ResourcesRaided) uuid.UUID { return e.DefenderVillage }),
		on(list, func(e *events.TroopTrainingCompleted) uuid.UUID { return e.VillageID }),
		on(list, func(e *events.TroopsSent) uuid.UUID { return e.FromVillageID }),
		on(list, func(e *events.TroopsReturned) uuid.UUID { return e.VillageID }),
		on(list, func(e *events.TroopsKilled) uuid.UUID { return e.VillageID }),
		on(list, func(e *events.ReinforcementArrived) uuid.UUID { return e.ToVillageID }),
		on(list, func(e *events.ReinforcementRecalled) uuid.UUID { return e.ToVillageID }),
		on(list, func(e *events.TroopsStarved) uuid.UUID { return e.VillageID }),
		cqrs.OnEvent(list.onPlusAccountActivated),
		cqrs.OnEvent(list.onTick),
		cqrs.OnEvent(list.onWorldEnded),
	)
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: list.Reset}
}

// on lets the economy of the village event concerns evolve with it.
func on[T any, PT interface {
	*T
	cqrs.Event
}](l *TodoList, village func(PT) uuid.UUID) cqrs.EventHandler {
	return cqrs.OnEvent[T, PT](func(ctx context.Context, e PT) error { return l.apply(ctx, village(e), e) })
}

func (l *TodoList) apply(ctx context.Context, villageID uuid.UUID, event cqrs.Event) error {
	l.todo.Update(ctx, villageID, func(v *Village) { v.Economy.Apply(&cqrs.Envelope{Event: event}) })
	return nil
}

func (l *TodoList) Reset(context.Context) error {
	l.ticks.Reset()
	l.todo.Reset()
	l.mu.Lock()
	l.plus = make(map[uuid.UUID]map[support.PlusFeature]int64)
	l.mu.Unlock()
	return nil
}

// Claim leases the villages that starve now, each with its owner's
// production bonus and the current tick.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Village], error) {
	claimed, err := l.todo.Claim(ctx, req, func(v Village) bool {
		tick := l.ticks.Get(v.WorldID)
		e := v.Economy
		e.Bonus = l.bonus(v.PlayerID, tick)
		return e.Starving(tick)
	})
	for i := range claimed {
		v := &claimed[i].Item
		v.CurrentTick = l.ticks.Get(v.WorldID)
		v.ProductionBonus = l.bonus(v.PlayerID, v.CurrentTick)
	}
	return claimed, err
}

// bonus is the player's Plus production bonus at tick, as plus_features
// gives it.
func (l *TodoList) bonus(playerID uuid.UUID, tick int64) [4]int {
	l.mu.Lock()
	defer l.mu.Unlock()
	until, ok := l.plus[playerID]
	if !ok {
		return [4]int{}
	}
	return plus_features.Features{Until: until, CurrentTick: tick}.ProductionBonus()
}

func (l *TodoList) onVillageCreated(ctx context.Context, event *events.VillageCreated) error {
	v := Village{WorldID: event.WorldID, VillageID: event.VillageID, PlayerID: event.PlayerID}
	v.Economy.Apply(&cqrs.Envelope{Event: event})
	l.todo.Put(ctx, event.VillageID, v)
	return nil
}

func (l *TodoList) onPlusAccountActivated(_ context.Context, event *events.PlusAccountActivated) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	until, ok := l.plus[event.PlayerID]
	if !ok {
		until = make(map[support.PlusFeature]int64)
		l.plus[event.PlayerID] = until
	}
	feature := event.Feature
	if feature == "" {
		feature = support.PlusAccount
	}
	until[feature] = event.ExpiresTick
	return nil
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.ticks.Delete(event.WorldID)
	l.todo.DeleteWhere(func(v Village) bool { return v.WorldID == event.WorldID })
	return nil
}
