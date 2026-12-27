// Package bot_players is a todo list: every village of a bot player
// (BotEnlisted) whose building queue is empty, due for the bot to decide
// what to build next. The bot_decisions processor works it off: a
// BuildingQueued takes the village off until its job is done or
// cancelled.
//
// The bot's pace is in game time: a village joins the list, or comes
// back to it after its job, due bots.ReactionTicks later (a jittered
// minute to five, divided by the world's speed). A bot that cannot
// afford its wish sends nothing and is claimed again when the lease
// runs out.
package bot_players

import (
	"context"
	"sync"

	"cqrs-travian/engine/bots"
	"cqrs-travian/engine/events"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "bot_players"

// Village is a bot's village on the list.
type Village struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	PlayerID  uuid.UUID
	Profile   bots.Profile
	// Queued counts the village's building jobs not yet done.
	Queued int
	// NextTick is when the bot looks at the village (again).
	NextTick int64
}

type worldKey struct {
	world    uuid.UUID
	username string
}

type TodoList struct {
	todo *infra.TodoList[uuid.UUID, Village]

	mu       sync.Mutex
	profiles map[worldKey]bots.Profile // enlisted bots
	players  map[worldKey]uuid.UUID    // usernames that joined
	bots     map[uuid.UUID]bots.Profile
	owners   map[uuid.UUID]uuid.UUID // village → player
	worlds   map[uuid.UUID]uuid.UUID // village → world
	speeds   map[uuid.UUID]int       // world → speed

	ticks infra.WorldTicks
}

func NewTodoList() *TodoList {
	l := &TodoList{todo: infra.NewTodoList[uuid.UUID, Village]()}
	l.clear()
	return l
}

func (l *TodoList) clear() {
	l.profiles = make(map[worldKey]bots.Profile)
	l.players = make(map[worldKey]uuid.UUID)
	l.bots = make(map[uuid.UUID]bots.Profile)
	l.owners = make(map[uuid.UUID]uuid.UUID)
	l.worlds = make(map[uuid.UUID]uuid.UUID)
	l.speeds = make(map[uuid.UUID]int)
}

// due is when the bot looks at village of world after something
// happened there now.
func (l *TodoList) due(world, village uuid.UUID) int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.dueLocked(world, village)
}

// dueLocked is due for a caller holding mu.
func (l *TodoList) dueLocked(world, village uuid.UUID) int64 {
	now := l.ticks.Get(world)
	return now + bots.ReactionTicks(village, now, l.speeds[world])
}

func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(func(_ context.Context, e *events.WorldCreated) error {
			list.mu.Lock()
			defer list.mu.Unlock()
			list.speeds[e.WorldID] = e.SpeedMultiplier
			return nil
		}),
		cqrs.OnEvent(func(_ context.Context, e *events.Tick) error {
			list.ticks.Set(e.WorldID, e.TickCount)
			return nil
		}),
		cqrs.OnEvent(list.onBotEnlisted),
		cqrs.OnEvent(list.onPlayerJoinedWorld),
		cqrs.OnEvent(list.onVillageCreated),
		cqrs.OnEvent(list.onVillageConquered),
		cqrs.OnEvent(func(ctx context.Context, e *events.BuildingQueued) error {
			list.todo.Update(ctx, e.VillageID, func(v *Village) { v.Queued++ })
			return nil
		}),
		cqrs.OnEvent(func(ctx context.Context, e *events.BuildingCompleted) error {
			list.done(ctx, e.WorldID, e.VillageID)
			return nil
		}),
		cqrs.OnEvent(func(ctx context.Context, e *events.BuildingCancelled) error {
			list.done(ctx, e.WorldID, e.VillageID)
			return nil
		}),
		cqrs.OnEvent(list.onWorldEnded),
	)
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: list.Reset}
}

func (l *TodoList) Reset(context.Context) error {
	l.todo.Reset()
	l.ticks.Reset()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.clear()
	return nil
}

func (l *TodoList) done(ctx context.Context, world, village uuid.UUID) {
	next := l.due(world, village)
	l.todo.Update(ctx, village, func(v *Village) {
		v.Queued = max(v.Queued-1, 0)
		v.NextTick = next
	})
}

func (l *TodoList) onBotEnlisted(ctx context.Context, e *events.BotEnlisted) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	key := worldKey{e.WorldID, e.Username}
	profile := bots.Profile(e.Profile)
	l.profiles[key] = profile
	if player, ok := l.players[key]; ok {
		l.enlist(ctx, e.WorldID, player, profile)
	}
	return nil
}

func (l *TodoList) onPlayerJoinedWorld(ctx context.Context, e *events.PlayerJoinedWorld) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	key := worldKey{e.WorldID, e.Username}
	l.players[key] = e.PlayerID
	if profile, ok := l.profiles[key]; ok {
		l.enlist(ctx, e.WorldID, e.PlayerID, profile)
	}
	return nil
}

// enlist makes player a bot and puts the villages it already has on the
// list. The caller holds mu.
func (l *TodoList) enlist(ctx context.Context, world, player uuid.UUID, profile bots.Profile) {
	l.bots[player] = profile
	for village, owner := range l.owners {
		if owner == player {
			l.todo.Put(ctx, village, Village{WorldID: world, VillageID: village, PlayerID: player, Profile: profile, NextTick: l.dueLocked(world, village)})
		}
	}
}

func (l *TodoList) onVillageCreated(ctx context.Context, e *events.VillageCreated) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.owners[e.VillageID] = e.PlayerID
	l.worlds[e.VillageID] = e.WorldID
	if profile, ok := l.bots[e.PlayerID]; ok {
		l.todo.Put(ctx, e.VillageID, Village{WorldID: e.WorldID, VillageID: e.VillageID, PlayerID: e.PlayerID, Profile: profile, NextTick: l.dueLocked(e.WorldID, e.VillageID)})
	}
	return nil
}

// onVillageConquered hands the village to its new owner: on the list
// when that is a bot, off it otherwise.
func (l *TodoList) onVillageConquered(ctx context.Context, e *events.VillageConquered) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.owners[e.VillageID] = e.NewOwnerID
	l.todo.Delete(e.VillageID)
	if profile, ok := l.bots[e.NewOwnerID]; ok {
		world := l.worlds[e.VillageID]
		l.todo.Put(ctx, e.VillageID, Village{WorldID: world, VillageID: e.VillageID, PlayerID: e.NewOwnerID, Profile: profile, NextTick: l.dueLocked(world, e.VillageID)})
	}
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, e *events.WorldEnded) error {
	l.todo.DeleteWhere(func(v Village) bool { return v.WorldID == e.WorldID })
	l.ticks.Delete(e.WorldID)
	return nil
}

// Claim leases the bot villages with nothing in their building queue
// whose bot is due to look.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Village], error) {
	return l.todo.Claim(ctx, req, func(v Village) bool {
		return v.Queued == 0 && v.NextTick <= l.ticks.Get(v.WorldID)
	})
}

// Items is a snapshot of the list, for tests and the dashboard.
func (l *TodoList) Items() []Village { return l.todo.Items() }
