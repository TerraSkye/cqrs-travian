// Package trade_payments_due is a todo list: every accepted trade offer
// whose acceptor has not yet sent what it owes. The trade_payment
// processor works it off at once; an item leaves the list when the
// acceptor's merchants depart (MerchantsSent with the payment's trade id).
package trade_payments_due

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "trade_payments_due"

// Payment is what an acceptor owes for an offer: the resources its
// merchants carry to the offerer.
type Payment struct {
	WorldID       uuid.UUID
	OfferID       uuid.UUID
	TradeID       uuid.UUID
	VillageID     uuid.UUID // the accepting village, who pays
	ToVillageID   uuid.UUID // the offering village
	Resources     support.Resources
	MerchantCount int
	DepartureTick int64
	ArrivalTick   int64
}

type TodoList struct {
	todo *infra.TodoList[uuid.UUID, Payment]
}

func NewTodoList() *TodoList { return &TodoList{todo: infra.NewTodoList[uuid.UUID, Payment]()} }

func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onTradeOfferAccepted),
		cqrs.OnEvent(list.onMerchantsSent),
		cqrs.OnEvent(list.onWorldEnded),
	)
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: list.Reset}
}

func (l *TodoList) Reset(context.Context) error {
	l.todo.Reset()
	return nil
}

// Claim leases payments; every one is due at once.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Payment], error) {
	return l.todo.Claim(ctx, req, func(Payment) bool { return true })
}

func (l *TodoList) onTradeOfferAccepted(ctx context.Context, event *events.TradeOfferAccepted) error {
	l.todo.Put(ctx, event.PaymentTradeID, Payment{
		WorldID:       event.WorldID,
		OfferID:       event.OfferID,
		TradeID:       event.PaymentTradeID,
		VillageID:     event.AcceptingVillage,
		ToVillageID:   event.OfferingVillage,
		Resources:     event.Payment,
		MerchantCount: event.PaymentMerchants,
		DepartureTick: event.Tick,
		ArrivalTick:   event.PaymentArrivalTick,
	})
	return nil
}

func (l *TodoList) onMerchantsSent(_ context.Context, event *events.MerchantsSent) error {
	l.todo.Delete(event.TradeID)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.todo.DeleteWhere(func(p Payment) bool { return p.WorldID == event.WorldID })
	return nil
}
