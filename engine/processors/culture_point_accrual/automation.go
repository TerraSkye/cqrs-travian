// Package culture_point_accrual pays players the culture points their
// villages earned: it works off players_due_culture and sends
// accrue_culture_points commands.
package culture_point_accrual

import (
	"context"
	"cqrs-travian/engine/slices/accrue_culture_points"
	"cqrs-travian/engine/slices/players_due_culture"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

func NewAutomation(list *players_due_culture.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[players_due_culture.Player]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[players_due_culture.Player]]{
		Name:       "culture_point_accrual",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
	}
}

func (p *processor) execute(ctx context.Context, t infra.Todo[players_due_culture.Player]) error {
	_, err := p.bus.Dispatch(ctx, accrue_culture_points.Command{
		WorldID:    t.Item.WorldID,
		PlayerID:   t.Item.PlayerID,
		RatePerDay: t.Item.RatePerDay,
		FromTick:   t.Item.ProducedThrough,
		ToTick:     t.Item.CurrentTick,
	})
	return err
}
