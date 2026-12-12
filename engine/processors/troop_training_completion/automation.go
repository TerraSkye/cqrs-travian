package troop_training_completion

import (
	"context"
	"cqrs-travian/engine/slices/complete_troop_training"
	"cqrs-travian/engine/slices/troops_in_training"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

// NewAutomation works off list, running execute for every item it claims.
func NewAutomation(list *troops_in_training.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[troops_in_training.Batch]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[troops_in_training.Batch]]{
		Name:       "troop_training_completion",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
	}
}

// execute completes one batch whose training has finished.
func (p *processor) execute(ctx context.Context, t infra.Todo[troops_in_training.Batch]) error {
	_, err := p.bus.Dispatch(ctx, complete_troop_training.Command{
		WorldID:     t.Item.WorldID,
		VillageID:   t.Item.VillageID,
		QueueID:     t.Item.QueueID,
		TroopType:   t.Item.TroopType,
		Amount:      t.Item.Due(t.Item.CurrentTick),
		CurrentTick: t.Item.CurrentTick,
	})
	return err
}
