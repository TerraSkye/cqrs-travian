package resource_producer

import (
	"context"
	"cqrs-travian/engine/slices/resource_production"
	"cqrs-travian/engine/slices/villages_due_production"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

// NewAutomation works off list, running execute for every item it claims.
func NewAutomation(list *villages_due_production.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[villages_due_production.Village]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[villages_due_production.Village]]{
		Name:       "resource_producer",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
	}
}

// execute produces resources for the next tick a village has not produced
// for, so a village that fell behind catches up one tick at a time.
func (p *processor) execute(ctx context.Context, t infra.Todo[villages_due_production.Village]) error {
	_, err := p.bus.Dispatch(ctx, resource_production.Command{
		WorldID:   t.Item.WorldID,
		VillageID: t.Item.VillageID,
		Rate:      t.Item.Rate(),
		FromTick:  t.Item.ProducedThrough,
		ToTick:    t.Item.CurrentTick,
	})
	return err
}
