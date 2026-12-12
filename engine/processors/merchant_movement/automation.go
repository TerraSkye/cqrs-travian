// Package merchant_movement completes trades: it delivers what arriving
// merchants carry and brings returning merchants home.
package merchant_movement

import (
	"context"
	"cqrs-travian/engine/slices/merchants_en_route"
	"cqrs-travian/engine/slices/send_resources"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

func NewAutomation(list *merchants_en_route.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[merchants_en_route.Trade]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[merchants_en_route.Trade]]{
		Name:       "merchant_movement",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
	}
}

func (p *processor) execute(ctx context.Context, t infra.Todo[merchants_en_route.Trade]) error {
	trade := t.Item
	if trade.Phase == merchants_en_route.Returning {
		_, err := p.bus.Dispatch(ctx, send_resources.ReturnCommand{WorldID: trade.WorldID, VillageID: trade.FromVillageID, TradeID: trade.TradeID})
		return err
	}
	_, err := p.bus.Dispatch(ctx, send_resources.DeliverCommand{
		WorldID:       trade.WorldID,
		VillageID:     trade.ToVillageID,
		FromVillageID: trade.FromVillageID,
		TradeID:       trade.TradeID,
		Resources:     trade.Resources,
		MerchantCount: trade.MerchantCount,
		CurrentTick:   trade.CurrentTick,
	})
	return err
}
