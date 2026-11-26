package players_due_culture

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "players_due_culture"

// MinAccrualInterval is the least number of ticks between two payouts of a
// player, as the original recounted every ten minutes.
const MinAccrualInterval = 600

// SecondsPerDay is the day the rates are per.
const SecondsPerDay = 86400

// Player is a player with what their villages earn.
type Player struct {
	WorldID         uuid.UUID
	PlayerID        uuid.UUID
	RatePerDay      int64 // at the world's speed
	ProducedThrough int64
	Carry           int64
	CurrentTick     int64 // when the item was claimed
}

// Due reports whether a whole point is to be paid at tick.
func (p Player) Due(tick int64) bool {
	elapsed := tick - p.ProducedThrough
	return elapsed >= MinAccrualInterval && p.Carry+p.RatePerDay*elapsed*support.SecondsPerTick >= SecondsPerDay
}

// CulturePointsPerDay is what a village's buildings earn per day, from
// their types and levels (Building::recountCP).
func CulturePointsPerDay(types [41]support.BuildingType, levels [41]int) int64 {
	var cp int64
	for slot := 1; slot <= 40; slot++ {
		if types[slot] != 0 {
			cp += int64(support.CulturePointsPerDay(types[slot], levels[slot]))
		}
	}
	return cp
}

type village struct {
	playerID uuid.UUID
	types    [41]support.BuildingType
	levels   [41]int
}

// TodoList lists the players, keyed by PlayerID.
type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[uuid.UUID, Player]

	mu       sync.Mutex
	speeds   map[uuid.UUID]int      // world → speed
	villages map[uuid.UUID]*village // village → buildings and owner
}

func NewTodoList() *TodoList {
	return &TodoList{
		todo:     infra.NewTodoList[uuid.UUID, Player](),
		speeds:   make(map[uuid.UUID]int),
		villages: make(map[uuid.UUID]*village),
	}
}

func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onWorldCreated),
		cqrs.OnEvent(list.onPlayerJoinedWorld),
		cqrs.OnEvent(list.onVillageCreated),
		cqrs.OnEvent(list.onBuildingCompleted),
		cqrs.OnEvent(list.onBuildingDemolished),
		cqrs.OnEvent(list.onBuildingDestroyed),
		cqrs.OnEvent(list.onCulturePointsEarned),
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

func (l *TodoList) Reset(context.Context) error {
	l.mu.Lock()
	l.speeds = make(map[uuid.UUID]int)
	l.villages = make(map[uuid.UUID]*village)
	l.mu.Unlock()
	l.ticks.Reset()
	l.todo.Reset()
	return nil
}

// Claim leases the players with a point to pay, each with the tick to pay
// through.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Player], error) {
	claimed, err := l.todo.Claim(ctx, req, func(p Player) bool {
		return p.Due(l.ticks.Get(p.WorldID))
	})
	for i := range claimed {
		claimed[i].Item.CurrentTick = l.ticks.Get(claimed[i].Item.WorldID)
	}
	return claimed, err
}

func (l *TodoList) onWorldCreated(_ context.Context, event *events.WorldCreated) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.speeds[event.WorldID] = max(event.SpeedMultiplier, 1)
	return nil
}

func (l *TodoList) onPlayerJoinedWorld(ctx context.Context, event *events.PlayerJoinedWorld) error {
	l.todo.Put(ctx, event.PlayerID, Player{
		WorldID:         event.WorldID,
		PlayerID:        event.PlayerID,
		ProducedThrough: l.ticks.Get(event.WorldID),
	})
	return nil
}

func (l *TodoList) onVillageCreated(ctx context.Context, event *events.VillageCreated) error {
	l.mu.Lock()
	v := &village{playerID: event.PlayerID}
	for i, t := range event.ResourceFieldLayout {
		v.types[i+1] = t
	}
	l.villages[event.VillageID] = v
	l.mu.Unlock()
	l.refresh(ctx, event.PlayerID)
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

func (l *TodoList) setLevel(ctx context.Context, villageID uuid.UUID, slot int, buildingType support.BuildingType, level int) {
	if slot < 1 || slot > 40 {
		return
	}
	l.mu.Lock()
	v, ok := l.villages[villageID]
	if !ok {
		l.mu.Unlock()
		return
	}
	v.types[slot] = buildingType
	v.levels[slot] = level
	if level == 0 && slot > 18 {
		v.types[slot] = 0
	}
	player := v.playerID
	l.mu.Unlock()
	l.refresh(ctx, player)
}

// refresh recomputes a player's rate from their villages.
func (l *TodoList) refresh(ctx context.Context, playerID uuid.UUID) {
	l.mu.Lock()
	var rate int64
	for _, v := range l.villages {
		if v.playerID == playerID {
			rate += CulturePointsPerDay(v.types, v.levels)
		}
	}
	l.mu.Unlock()
	l.todo.Update(ctx, playerID, func(p *Player) {
		l.mu.Lock()
		speed := max(l.speeds[p.WorldID], 1)
		l.mu.Unlock()
		p.RatePerDay = rate * int64(speed)
	})
}

func (l *TodoList) onCulturePointsEarned(ctx context.Context, event *events.CulturePointsEarned) error {
	l.todo.Update(ctx, event.PlayerID, func(p *Player) {
		if event.TickCount > p.ProducedThrough {
			p.ProducedThrough = event.TickCount
			p.Carry = event.Carry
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
	l.todo.DeleteWhere(func(p Player) bool { return p.WorldID == event.WorldID })
	return nil
}
