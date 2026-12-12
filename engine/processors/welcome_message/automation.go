// Package welcome_message sends every player that joins a world the
// welcome message, as Message::sendWelcome did from Account::generateBase.
package welcome_message

import (
	"context"
	"cqrs-travian/engine/slices/players_due_welcome"
	"cqrs-travian/engine/slices/send_message"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

// NewAutomation works off list, running execute for every item it claims.
func NewAutomation(list *players_due_welcome.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[players_due_welcome.Player]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[players_due_welcome.Player]]{
		Name:       "welcome_message",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
	}
}

// execute sends a player the welcome message.
func (p *processor) execute(ctx context.Context, t infra.Todo[players_due_welcome.Player]) error {
	_, err := p.bus.Dispatch(ctx, send_message.SendIGMCommand{
		WorldID:     t.Item.WorldID,
		MessageID:   send_message.WelcomeMessageID(t.Item.PlayerID),
		RecipientID: t.Item.PlayerID,
		Subject:     send_message.WelcomeSubject,
		Body: send_message.WelcomeMessage(send_message.Welcome{
			Username:        t.Item.Username,
			ServerName:      t.Item.ServerName,
			Started:         t.Item.Started,
			Players:         t.Item.Players,
			Alliances:       t.Item.Alliances,
			ProtectionHours: send_message.DefaultProtectionHours,
		}),
		CurrentTick: t.Item.CurrentTick,
	})
	return err
}
