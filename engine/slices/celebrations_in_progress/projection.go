// Package celebrations_in_progress is a todo list: every celebration, until
// it is recorded as completed, due at its end tick. The
// celebration_completion processor works it off.
package celebrations_in_progress

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "celebrations_in_progress"

type Celebration struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID
	CelebrationID uuid.UUID
	EndTick       int64
}

type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[uuid.UUID, Celebration]
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[uuid.UUID, Celebration]()}
}

func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onCelebrationStarted),
		cqrs.OnEvent(list.onCelebrationCompleted),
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

func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Celebration], error) {
	return l.todo.Claim(ctx, req, func(c Celebration) bool { return c.EndTick <= l.ticks.Get(c.WorldID) })
}

func (l *TodoList) onCelebrationStarted(ctx context.Context, event *events.CelebrationStarted) error {
	l.todo.Put(ctx, event.CelebrationID, Celebration{WorldID: event.WorldID, VillageID: event.VillageID, CelebrationID: event.CelebrationID, EndTick: event.EndTick})
	return nil
}

func (l *TodoList) onCelebrationCompleted(_ context.Context, event *events.CelebrationCompleted) error {
	l.todo.Delete(event.CelebrationID)
	return nil
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.ticks.Delete(event.WorldID)
	l.todo.DeleteWhere(func(c Celebration) bool { return c.WorldID == event.WorldID })
	return nil
}
