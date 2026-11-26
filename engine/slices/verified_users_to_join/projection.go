package verified_users_to_join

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
const ProjectionName = "verified_users_to_join"

// User is a verified user that has not joined their world yet.
type User struct {
	WorldID  uuid.UUID
	Username string
}

// TodoList lists the verified users that have not joined their world yet.
type TodoList struct {
	todo *infra.TodoList[User, User]
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[User, User]()}
}

// NewProjection keeps list up to date.
func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onUserAccountVerified),
		cqrs.OnEvent(list.onPlayerJoinedWorld),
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

// Claim leases verified users that have not joined yet.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[User], error) {
	return l.todo.Claim(ctx, req, func(User) bool { return true })
}

func (l *TodoList) onUserAccountVerified(ctx context.Context, event *events.UserAccountVerified) error {
	user := User{WorldID: event.WorldID, Username: event.Username}
	l.todo.Put(ctx, user, user)
	return nil
}

func (l *TodoList) onPlayerJoinedWorld(_ context.Context, event *events.PlayerJoinedWorld) error {
	l.todo.Delete(User{WorldID: event.WorldID, Username: event.Username})
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.todo.DeleteWhere(func(item User) bool { return item.WorldID == event.WorldID })
	return nil
}
