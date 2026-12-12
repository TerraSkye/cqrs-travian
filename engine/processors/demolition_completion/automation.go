package demolition_completion

import (
	"context"
	"cqrs-travian/engine/slices/demolish_building"
	"cqrs-travian/engine/slices/demolitions_in_progress"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

// NewAutomation works off list, running execute for every item it claims.
func NewAutomation(list *demolitions_in_progress.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[demolitions_in_progress.Demolition]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[demolitions_in_progress.Demolition]]{
		Name:       "demolition_completion",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
	}
}

// execute completes one demolition whose timer has expired.
func (p *processor) execute(ctx context.Context, t infra.Todo[demolitions_in_progress.Demolition]) error {
	_, err := p.bus.Dispatch(ctx, demolish_building.CompleteDemolitionCommand{
		WorldID:      t.Item.WorldID,
		VillageID:    t.Item.VillageID,
		DemolitionID: t.Item.DemolitionID,
		Slot:         t.Item.Slot,
		BuildingType: t.Item.BuildingType,
		NewLevel:     t.Item.NewLevel,
		CurrentTick:  t.Item.CurrentTick,
	})
	return err
}
