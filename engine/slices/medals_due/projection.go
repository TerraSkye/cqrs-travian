// Package medals_due is a todo list: every running world, due for its
// next weekly medals at the end of the week (award_medals.Interval after
// the last, the first a week after the world's start, tick 0). The
// weekly_medals processor works it off.
package medals_due

import (
	"context"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/award_medals"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "medals_due"

// World is a world's next award: Week at DueTick.
type World struct {
	WorldID uuid.UUID
	Week    int
	DueTick int64
}

type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[uuid.UUID, World]
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[uuid.UUID, World]()}
}

func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onWorldCreated),
		cqrs.OnEvent(list.onMedalsAwarded),
		cqrs.OnEvent(list.onTick),
		cqrs.OnEvent(list.onWorldEnded),
	)
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: list.Reset}
}

func (l *TodoList) Reset(context.Context) error {
	l.ticks.Reset()
	l.todo.Reset()
	return nil
}

func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[World], error) {
	return l.todo.Claim(ctx, req, func(w World) bool { return w.DueTick <= l.ticks.Get(w.WorldID) })
}

func (l *TodoList) onWorldCreated(ctx context.Context, event *events.WorldCreated) error {
	l.todo.Put(ctx, event.WorldID, World{WorldID: event.WorldID, Week: 1, DueTick: award_medals.Interval})
	return nil
}

func (l *TodoList) onMedalsAwarded(ctx context.Context, event *events.MedalsAwarded) error {
	next := event.Week + 1
	l.todo.Put(ctx, event.WorldID, World{WorldID: event.WorldID, Week: next, DueTick: int64(next) * award_medals.Interval})
	return nil
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.ticks.Delete(event.WorldID)
	l.todo.Delete(event.WorldID)
	return nil
}
