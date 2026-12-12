// Package trade_payment settles accepted trade offers: it sends the
// acceptor's merchants with what it owes, on the acceptor's stream, for
// every TradeOfferAccepted (accept_trade_offer.PayCommand).
package trade_payment

import (
	"context"
	"cqrs-travian/engine/slices/accept_trade_offer"
	"cqrs-travian/engine/slices/trade_payments_due"
	"cqrs-travian/infra"
	"time"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

func NewAutomation(list *trade_payments_due.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[trade_payments_due.Payment]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[trade_payments_due.Payment]]{
		Name:       "trade_payment",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
		// The acceptor sees its stock drop as soon as this runs; poll
		// often in case no nudge reaches the runner.
		PollInterval: time.Second,
	}
}

func (p *processor) execute(ctx context.Context, t infra.Todo[trade_payments_due.Payment]) error {
	payment := t.Item
	_, err := p.bus.Dispatch(ctx, accept_trade_offer.PayCommand{
		WorldID:       payment.WorldID,
		VillageID:     payment.VillageID,
		OfferID:       payment.OfferID,
		TradeID:       payment.TradeID,
		ToVillageID:   payment.ToVillageID,
		Resources:     payment.Resources,
		MerchantCount: payment.MerchantCount,
		DepartureTick: payment.DepartureTick,
		ArrivalTick:   payment.ArrivalTick,
	})
	return err
}
