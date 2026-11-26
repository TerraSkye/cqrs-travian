package world_progression

import (
	"context"
	"cqrs-travian/engine/slices/advance_tick"
	"cqrs-travian/engine/slices/running_worlds"
	"cqrs-travian/infra"
	"time"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

// NewAutomation works off list, running execute for every item it claims.
// The todo list only changes on events, while a world becomes due as time
// passes, so it checks at a short interval rather than waiting to be nudged.
func NewAutomation(list *running_worlds.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[running_worlds.World]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[running_worlds.World]]{
		Name:         "world_progression",
		TodoList:     list,
		Projection:   todoList,
		Work:         infra.Chained(p.execute),
		PollInterval: 50 * time.Millisecond,
		Lease:        5 * time.Second,
	}
}

// execute advances a world by one tick.
func (p *processor) execute(ctx context.Context, t infra.Todo[running_worlds.World]) error {
	_, err := p.bus.Dispatch(ctx, advance_tick.Command{
		WorldID:   t.Item.WorldID,
		TickCount: t.Item.LastTick + 1,
	})
	return err
}
