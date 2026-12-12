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

// Phase is where the party is.
type Phase string

const (
	ToTarget  Phase = "to_target"
	Returning Phase = "returning" // the tile was taken; on the way home
)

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
	Phase           Phase
	DueTick         int64 // arrival at the target, or back home
	CurrentTick     int64 // the world's tick when the item was claimed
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
	owners    map[uuid.UUID]owner     // village → owner
	usernames map[uuid.UUID]string    // player → username
	movements map[uuid.UUID]uuid.UUID // movement → the village it would found
}

func NewTodoList() *TodoList {
	return &TodoList{
		todo:      infra.NewTodoList[uuid.UUID, Party](),
		owners:    make(map[uuid.UUID]owner),
		usernames: make(map[uuid.UUID]string),
		movements: make(map[uuid.UUID]uuid.UUID),
	}
}

func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onPlayerJoinedWorld),
		cqrs.OnEvent(list.onVillageCreated),
		cqrs.OnEvent(list.onVillageConquered),
		cqrs.OnEvent(list.onTroopsSent),
		cqrs.OnEvent(list.onSettlersTurnedBack),
		cqrs.OnEvent(list.onTroopsReturned),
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
	l.movements = make(map[uuid.UUID]uuid.UUID)
	l.mu.Unlock()
	l.ticks.Reset()
	l.todo.Reset()
	return nil
}

// Claim leases the parties that have arrived, at the target or back home,
// each with the world's current tick.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Party], error) {
	claimed, err := l.todo.Claim(ctx, req, func(p Party) bool {
		return p.DueTick <= l.ticks.Get(p.WorldID)
	})
	for i := range claimed {
		claimed[i].Item.CurrentTick = l.ticks.Get(claimed[i].Item.WorldID)
	}
	return claimed, err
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

func (l *TodoList) onVillageConquered(_ context.Context, event *events.VillageConquered) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if o, ok := l.owners[event.VillageID]; ok {
		o.playerID = event.NewOwnerID
		o.tribe = event.Tribe
		l.owners[event.VillageID] = o
	}
	return nil
}

func (l *TodoList) onTroopsSent(ctx context.Context, event *events.TroopsSent) error {
	if event.MovementType != support.MovementSettle {
		return nil
	}
	l.mu.Lock()
	o := l.owners[event.FromVillageID]
	username := l.usernames[o.playerID]
	l.movements[event.MovementID] = event.ToVillageID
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
		Phase:           ToTarget,
		DueTick:         event.ArrivalTick,
	})
	return nil
}

func (l *TodoList) onSettlersTurnedBack(ctx context.Context, event *events.SettlersTurnedBack) error {
	l.todo.Update(ctx, event.NewVillageID, func(p *Party) {
		p.Phase = Returning
		p.DueTick = event.ArrivalTick
	})
	return nil
}

func (l *TodoList) onTroopsReturned(_ context.Context, event *events.TroopsReturned) error {
	l.mu.Lock()
	newVillageID, ok := l.movements[event.MovementID]
	delete(l.movements, event.MovementID)
	l.mu.Unlock()
	if ok {
		l.todo.Delete(newVillageID)
	}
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
