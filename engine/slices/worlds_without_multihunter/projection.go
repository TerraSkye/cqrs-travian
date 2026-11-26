package worlds_without_multihunter

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/projection"
)

// ProjectionName names the projection that keeps this todo list up to date.
const ProjectionName = "worlds_without_multihunter"

// Username is the name of the Multihunter account every world has.
const Username = "Multihunter"

// World is a world that has no Multihunter account yet.
type World struct {
	WorldID uuid.UUID
}

// TodoList lists the worlds that have no Multihunter account yet.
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
		cqrs.OnEvent(list.onUserAccountCreated),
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

// Claim leases worlds without a Multihunter.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[World], error) {
	return l.todo.Claim(ctx, req, func(World) bool { return true })
}

func (l *TodoList) onWorldCreated(ctx context.Context, event *events.WorldCreated) error {
	l.todo.Put(ctx, event.WorldID, World{WorldID: event.WorldID})
	return nil
}

func (l *TodoList) onUserAccountCreated(_ context.Context, event *events.UserAccountCreated) error {
	if event.Username == Username {
		l.todo.Delete(event.WorldID)
	}
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.todo.Delete(event.WorldID)
	return nil
}
