package village_creation

import (
	"context"
	"cqrs-travian/engine/slices/create_village"
	"cqrs-travian/engine/slices/players_without_village"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

// NewAutomation works off list, running execute for every item it claims.
func NewAutomation(list *players_without_village.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[players_without_village.Player]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[players_without_village.Player]]{
		Name:       "village_creation",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
	}
}

// execute creates a player's capital village.
func (p *processor) execute(ctx context.Context, t infra.Todo[players_without_village.Player]) error {
	_, err := p.bus.Dispatch(ctx, create_village.Command{
		WorldID:     t.Item.WorldID,
		PlayerID:    t.Item.PlayerID,
		VillageID:   t.Item.VillageID,
		Name:        t.Item.Username + "'s village",
		Coordinate:  t.Item.Coordinate,
		Tribe:       t.Item.Tribe,
		IsCapital:   true,
		Speed:       t.Item.Speed,
		CurrentTick: t.Item.CurrentTick,
	})
	return err
}
