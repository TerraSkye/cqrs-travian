package settlers_en_route

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/world"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "settlers_en_route"

// Party is a party of settlers on its way.
type Party struct {
	WorldID         uuid.UUID
	MovementID      uuid.UUID
	NewVillageID    uuid.UUID
	SourceVillageID uuid.UUID
	PlayerID        uuid.UUID
	Username        string
	Tribe           support.Tribe
	Speed           int
	Target          world.Coordinate
	ArrivalTick     int64
}

type owner struct {
	playerID uuid.UUID
	tribe    support.Tribe
	speed    int
}

// TodoList lists the parties, keyed by the village they will found.
type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[uuid.UUID, Party]

	mu        sync.Mutex
	owners    map[uuid.UUID]owner  // village → owner
	usernames map[uuid.UUID]string // player → username
}

func NewTodoList() *TodoList {
	return &TodoList{
		todo:      infra.NewTodoList[uuid.UUID, Party](),
		owners:    make(map[uuid.UUID]owner),
		usernames: make(map[uuid.UUID]string),
	}
}

func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onPlayerJoinedWorld),
		cqrs.OnEvent(list.onVillageCreated),
		cqrs.OnEvent(list.onTroopsSent),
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
	l.owners = make(map[uuid.UUID]owner)
	l.usernames = make(map[uuid.UUID]string)
	l.mu.Unlock()
	l.ticks.Reset()
	l.todo.Reset()
	return nil
}

// Claim leases the parties that have arrived.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Party], error) {
	return l.todo.Claim(ctx, req, func(p Party) bool {
		return p.ArrivalTick <= l.ticks.Get(p.WorldID)
	})
}

func (l *TodoList) onPlayerJoinedWorld(_ context.Context, event *events.PlayerJoinedWorld) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.usernames[event.PlayerID] = event.Username
	return nil
}

func (l *TodoList) onVillageCreated(_ context.Context, event *events.VillageCreated) error {
	l.mu.Lock()
	l.owners[event.VillageID] = owner{playerID: event.PlayerID, tribe: event.Tribe, speed: max(event.SpeedMultiplier, 1)}
	l.mu.Unlock()
	l.todo.Delete(event.VillageID)
	return nil
}

func (l *TodoList) onTroopsSent(ctx context.Context, event *events.TroopsSent) error {
	if event.MovementType != support.MovementSettle {
		return nil
	}
	l.mu.Lock()
	o := l.owners[event.FromVillageID]
	username := l.usernames[o.playerID]
	l.mu.Unlock()
	l.todo.Put(ctx, event.ToVillageID, Party{
		WorldID:         event.WorldID,
		MovementID:      event.MovementID,
		NewVillageID:    event.ToVillageID,
		SourceVillageID: event.FromVillageID,
		PlayerID:        o.playerID,
		Username:        username,
		Tribe:           o.tribe,
		Speed:           o.speed,
		Target:          world.NewCoordinate(event.ToX, event.ToY),
		ArrivalTick:     event.ArrivalTick,
	})
	return nil
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.ticks.Delete(event.WorldID)
	l.todo.DeleteWhere(func(p Party) bool { return p.WorldID == event.WorldID })
	return nil
}

// Drop forgets a party whose settlers found the tile taken.
func (l *TodoList) Drop(newVillageID uuid.UUID) { l.todo.Delete(newVillageID) }
