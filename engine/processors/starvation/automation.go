// Package starvation lets the troops die that their villages cannot
// feed (Automation::starvation): it works off starving_villages with
// starve_troops.
package starvation

import (
	"context"

	"cqrs-travian/engine/slices/starve_troops"
	"cqrs-travian/engine/slices/starving_villages"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

func NewAutomation(list *starving_villages.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[starving_villages.Village]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[starving_villages.Village]]{
		Name:       "starvation",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
	}
}

func (p *processor) execute(ctx context.Context, t infra.Todo[starving_villages.Village]) error {
	v := t.Item
	_, err := p.bus.Dispatch(ctx, starve_troops.Command{WorldID: v.WorldID, VillageID: v.VillageID, ProductionBonus: v.ProductionBonus, CurrentTick: v.CurrentTick})
	return err
}
