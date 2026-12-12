package players_due_welcome

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/send_message"
	"cqrs-travian/infra"
	"sync"
	"time"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/projection"
)

// ProjectionName names the projection that keeps this todo list up to date.
const ProjectionName = "players_due_welcome"

// Player is a player that joined a world and is owed the welcome message.
type Player struct {
	WorldID     uuid.UUID
	PlayerID    uuid.UUID
	Username    string
	ServerName  string    // the world's name
	Started     time.Time // when the world was created
	Players     int       // players in the world, this one included
	Alliances   int       // alliances in the world (Database::countAlli)
	CurrentTick int64     // the world's tick when the player joined
}

type worldInfo struct {
	name      string
	started   time.Time
	players   int
	alliances int
}

// TodoList lists the players owed the welcome message, keyed by PlayerID.
type TodoList struct {
	todo   *infra.TodoList[uuid.UUID, Player]
	mu     sync.Mutex
	worlds map[uuid.UUID]worldInfo
	ticks  infra.WorldTicks
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[uuid.UUID, Player](), worlds: make(map[uuid.UUID]worldInfo)}
}

// NewProjection keeps list up to date.
func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onWorldCreated),
		cqrs.OnEvent(list.onPlayerJoinedWorld),
		cqrs.OnEvent(list.onAllianceCreated),
		cqrs.OnEvent(list.onAllianceDisbanded),
		cqrs.OnEvent(list.onIGMSent),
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
	l.mu.Lock()
	l.worlds = make(map[uuid.UUID]worldInfo)
	l.mu.Unlock()
	l.ticks.Reset()
	l.todo.Reset()
	return nil
}

// Claim leases players owed the welcome message.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Player], error) {
	return l.todo.Claim(ctx, req, func(Player) bool { return true })
}

func (l *TodoList) onWorldCreated(ctx context.Context, event *events.WorldCreated) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.worlds[event.WorldID] = worldInfo{name: event.Name, started: cqrs.OccurredAtFromContext(ctx)}
	return nil
}

func (l *TodoList) onPlayerJoinedWorld(ctx context.Context, event *events.PlayerJoinedWorld) error {
	l.mu.Lock()
	w := l.worlds[event.WorldID]
	w.players++
	l.worlds[event.WorldID] = w
	l.mu.Unlock()
	l.todo.Put(ctx, event.PlayerID, Player{
		WorldID:     event.WorldID,
		PlayerID:    event.PlayerID,
		Username:    event.Username,
		ServerName:  w.name,
		Started:     w.started,
		Players:     w.players,
		Alliances:   w.alliances,
		CurrentTick: l.ticks.Get(event.WorldID),
	})
	return nil
}

func (l *TodoList) onAllianceCreated(_ context.Context, event *events.AllianceCreated) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	w := l.worlds[event.WorldID]
	w.alliances++
	l.worlds[event.WorldID] = w
	return nil
}

func (l *TodoList) onAllianceDisbanded(_ context.Context, event *events.AllianceDisbanded) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	w := l.worlds[event.WorldID]
	w.alliances = max(w.alliances-1, 0)
	l.worlds[event.WorldID] = w
	return nil
}

func (l *TodoList) onIGMSent(_ context.Context, event *events.IGMSent) error {
	if event.MessageID == send_message.WelcomeMessageID(event.RecipientID) {
		l.todo.Delete(event.RecipientID)
	}
	return nil
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.mu.Lock()
	delete(l.worlds, event.WorldID)
	l.mu.Unlock()
	l.ticks.Delete(event.WorldID)
	l.todo.DeleteWhere(func(item Player) bool { return item.WorldID == event.WorldID })
	return nil
}
