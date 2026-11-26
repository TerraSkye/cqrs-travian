package multihunter

import (
	"context"
	"cqrs-travian/engine/slices/create_user_account"
	"cqrs-travian/engine/slices/worlds_without_multihunter"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/world"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

// NewAutomation works off list, running execute for every item it claims.
func NewAutomation(list *worlds_without_multihunter.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[worlds_without_multihunter.World]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[worlds_without_multihunter.World]]{
		Name:       "multihunter",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
	}
}

// execute creates a world's Multihunter account.
func (p *processor) execute(ctx context.Context, t infra.Todo[worlds_without_multihunter.World]) error {
	_, err := p.bus.Dispatch(ctx, create_user_account.Command{
		WorldID:    t.Item.WorldID,
		Username:   worlds_without_multihunter.Username,
		Email:      "multihunter@example.com",
		Password:   uuid.New().String(),
		Tribe:      support.Roman,
		Quadrant:   world.QuadrantNE,
		AutoVerify: true,
	})
	return err
}
