package running_worlds

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/infra"
	"time"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/projection"
)

// ProjectionName names the projection that keeps this todo list up to date.
const ProjectionName = "running_worlds"

// World is a running world with its last tick.
type World struct {
	WorldID    uuid.UUID
	Interval   time.Duration // real time between two ticks
	LastTick   int64
	LastTickAt time.Time
}

// TodoList lists the running worlds, each due for its next tick once its
// interval has passed since the last one.
type TodoList struct {
	todo *infra.TodoList[uuid.UUID, World]
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[uuid.UUID, World]()}
}

// NewProjection keeps list up to date.
func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onWorldCreated),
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
	l.todo.Reset()
	return nil
}

// Claim leases the worlds due for their next tick.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[World], error) {
	now := time.Now()
	return l.todo.Claim(ctx, req, func(w World) bool {
		return !now.Before(w.LastTickAt.Add(w.Interval))
	})
}

func (l *TodoList) onWorldCreated(ctx context.Context, event *events.WorldCreated) error {
	l.todo.Put(ctx, event.WorldID, World{
		WorldID:    event.WorldID,
		Interval:   time.Minute / time.Duration(max(event.TicksPerMinute, 1)),
		LastTickAt: cqrs.OccurredAtFromContext(ctx),
	})
	return nil
}

func (l *TodoList) onTick(ctx context.Context, event *events.Tick) error {
	l.todo.Update(ctx, event.WorldID, func(w *World) {
		w.LastTick = event.TickCount
		w.LastTickAt = cqrs.OccurredAtFromContext(ctx)
	})
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.todo.Delete(event.WorldID)
	return nil
}
