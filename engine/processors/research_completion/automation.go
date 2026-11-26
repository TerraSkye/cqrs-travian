package research_completion

import (
	"context"
	"cqrs-travian/engine/slices/complete_research"
	"cqrs-travian/engine/slices/research_in_progress"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

// NewAutomation works off list, running execute for every item it claims.
func NewAutomation(list *research_in_progress.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[research_in_progress.Research]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[research_in_progress.Research]]{
		Name:       "research_completion",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
	}
}

// execute completes one research whose EndTick is reached.
func (p *processor) execute(ctx context.Context, t infra.Todo[research_in_progress.Research]) error {
	_, err := p.bus.Dispatch(ctx, complete_research.Command{
		WorldID:   t.Item.WorldID,
		VillageID: t.Item.VillageID,
		TroopType: t.Item.TroopType,
	})
	return err
}
