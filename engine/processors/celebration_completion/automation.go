// Package celebration_completion ends the celebrations whose time is up.
package celebration_completion

import (
	"context"
	"cqrs-travian/engine/slices/celebrations_in_progress"
	"cqrs-travian/engine/slices/hold_celebration"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

func NewAutomation(list *celebrations_in_progress.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[celebrations_in_progress.Celebration]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[celebrations_in_progress.Celebration]]{
		Name:       "celebration_completion",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
	}
}

func (p *processor) execute(ctx context.Context, t infra.Todo[celebrations_in_progress.Celebration]) error {
	_, err := p.bus.Dispatch(ctx, hold_celebration.CompleteCommand{WorldID: t.Item.WorldID, VillageID: t.Item.VillageID, CelebrationID: t.Item.CelebrationID})
	return err
}
