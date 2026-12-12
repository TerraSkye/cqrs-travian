package building_completion

import (
	"context"
	"cqrs-travian/engine/slices/buildings_under_construction"
	"cqrs-travian/engine/slices/complete_building"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

// NewAutomation works off list, running execute for every item it claims.
func NewAutomation(list *buildings_under_construction.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[buildings_under_construction.Building]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[buildings_under_construction.Building]]{
		Name:       "building_completion",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
	}
}

// execute completes one building whose construction has finished.
func (p *processor) execute(ctx context.Context, t infra.Todo[buildings_under_construction.Building]) error {
	_, err := p.bus.Dispatch(ctx, complete_building.Command{
		WorldID:      t.Item.WorldID,
		VillageID:    t.Item.VillageID,
		QueueID:      t.Item.QueueID,
		BuildingType: t.Item.BuildingType,
		Slot:         t.Item.Slot,
		NewLevel:     t.Item.NewLevel,
		CurrentTick:  t.Item.CurrentTick,
	})
	return err
}
