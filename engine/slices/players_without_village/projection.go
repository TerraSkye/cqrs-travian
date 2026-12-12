package players_without_village

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/world"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/projection"
)

// ProjectionName names the projection that keeps this todo list up to date.
const ProjectionName = "players_without_village"

// Player is a player that joined a world and has no capital village yet.
type Player struct {
	WorldID     uuid.UUID
	PlayerID    uuid.UUID
	VillageID   uuid.UUID
	Username    string
	Tribe       support.Tribe
	Coordinate  world.Coordinate
	Speed       int   // the world's speed multiplier, for the village
	CurrentTick int64 // the world's tick when the item was claimed: the village produces from it
}

// TodoList lists the players that joined a world, keyed by the VillageID of
// their capital, until that village is created.
type TodoList struct {
	todo   *infra.TodoList[uuid.UUID, Player]
	speeds infra.WorldTicks // speed multiplier per world (a tick-sized int per world)
	ticks  infra.WorldTicks
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[uuid.UUID, Player]()}
}

// NewProjection keeps list up to date.
func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onWorldCreated),
		cqrs.OnEvent(list.onPlayerJoinedWorld),
		cqrs.OnEvent(list.onVillageCreated),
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
	l.speeds.Reset()
	l.ticks.Reset()
	l.todo.Reset()
	return nil
}

// Claim leases players without a capital village, each with the world's
// tick it was claimed at.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Player], error) {
	claimed, err := l.todo.Claim(ctx, req, func(Player) bool { return true })
	for i := range claimed {
		claimed[i].Item.CurrentTick = l.ticks.Get(claimed[i].Item.WorldID)
	}
	return claimed, err
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldCreated(_ context.Context, event *events.WorldCreated) error {
	l.speeds.Set(event.WorldID, int64(max(event.SpeedMultiplier, 1)))
	return nil
}

func (l *TodoList) onPlayerJoinedWorld(ctx context.Context, event *events.PlayerJoinedWorld) error {
	l.todo.Put(ctx, event.VillageID, Player{
		WorldID:    event.WorldID,
		PlayerID:   event.PlayerID,
		VillageID:  event.VillageID,
		Username:   event.Username,
		Tribe:      event.Tribe,
		Coordinate: event.Coordinate,
		Speed:      int(max(l.speeds.Get(event.WorldID), 1)),
	})
	return nil
}

func (l *TodoList) onVillageCreated(_ context.Context, event *events.VillageCreated) error {
	l.todo.Delete(event.VillageID)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.ticks.Delete(event.WorldID)
	l.todo.DeleteWhere(func(item Player) bool { return item.WorldID == event.WorldID })
	return nil
}
