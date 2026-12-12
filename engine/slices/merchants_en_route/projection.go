// Package merchants_en_route is a todo list: every trade on its way, first
// to the target (due at arrival) and then back home (due when the
// merchants are back). The merchant_movement processor works it off.
package merchants_en_route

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

const ProjectionName = "merchants_en_route"

// Phase is where the merchants are.
type Phase string

const (
	ToTarget  Phase = "to_target"
	Returning Phase = "returning"
)

type Trade struct {
	WorldID       uuid.UUID
	TradeID       uuid.UUID
	FromVillageID uuid.UUID
	ToVillageID   uuid.UUID
	Resources     support.Resources
	MerchantCount int
	Phase         Phase
	DueTick       int64 // arrival, then return
	CurrentTick   int64 // the world's tick when the item was claimed
	travel        int64
}

type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[uuid.UUID, Trade]
}

func NewTodoList() *TodoList { return &TodoList{todo: infra.NewTodoList[uuid.UUID, Trade]()} }

func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onMerchantsSent),
		cqrs.OnEvent(list.onMerchantsArrived),
		cqrs.OnEvent(list.onMerchantsReturned),
		cqrs.OnEvent(list.onTick),
		cqrs.OnEvent(list.onWorldEnded),
	)
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: list.Reset}
}

func (l *TodoList) Reset(context.Context) error {
	l.ticks.Reset()
	l.todo.Reset()
	return nil
}

// Claim leases the trades that are due, each with the tick it was
// claimed at.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Trade], error) {
	claimed, err := l.todo.Claim(ctx, req, func(t Trade) bool { return t.DueTick <= l.ticks.Get(t.WorldID) })
	for i := range claimed {
		claimed[i].Item.CurrentTick = l.ticks.Get(claimed[i].Item.WorldID)
	}
	return claimed, err
}

func (l *TodoList) onMerchantsSent(ctx context.Context, event *events.MerchantsSent) error {
	l.todo.Put(ctx, event.TradeID, Trade{
		WorldID:       event.WorldID,
		TradeID:       event.TradeID,
		FromVillageID: event.FromVillageID,
		ToVillageID:   event.ToVillageID,
		Resources:     event.Resources,
		MerchantCount: event.MerchantCount,
		Phase:         ToTarget,
		DueTick:       event.ArrivalTick,
		travel:        event.ArrivalTick - event.DepartureTick,
	})
	return nil
}

func (l *TodoList) onMerchantsArrived(ctx context.Context, event *events.MerchantsArrived) error {
	l.todo.Update(ctx, event.TradeID, func(t *Trade) {
		t.Phase = Returning
		t.DueTick += t.travel
	})
	return nil
}

func (l *TodoList) onMerchantsReturned(_ context.Context, event *events.MerchantsReturned) error {
	l.todo.Delete(event.TradeID)
	return nil
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.ticks.Delete(event.WorldID)
	l.todo.DeleteWhere(func(t Trade) bool { return t.WorldID == event.WorldID })
	return nil
}
