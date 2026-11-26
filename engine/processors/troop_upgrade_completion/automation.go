package troop_upgrade_completion

import (
	"context"
	"cqrs-travian/engine/slices/complete_troop_upgrade"
	"cqrs-travian/engine/slices/troop_upgrades_in_progress"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

// NewAutomation works off list, running execute for every item it claims.
func NewAutomation(list *troop_upgrades_in_progress.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[troop_upgrades_in_progress.Upgrade]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[troop_upgrades_in_progress.Upgrade]]{
		Name:       "troop_upgrade_completion",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
	}
}

// execute completes one upgrade whose EndTick is reached.
func (p *processor) execute(ctx context.Context, t infra.Todo[troop_upgrades_in_progress.Upgrade]) error {
	_, err := p.bus.Dispatch(ctx, complete_troop_upgrade.Command{
		WorldID:     t.Item.WorldID,
		VillageID:   t.Item.VillageID,
		TroopType:   t.Item.TroopType,
		UpgradeType: t.Item.UpgradeType,
		NewLevel:    t.Item.NewLevel,
	})
	return err
}
