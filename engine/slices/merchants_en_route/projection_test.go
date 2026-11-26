package merchants_en_route

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"
	"time"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

func TestTradeGoesThereAndBack(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	world, trade := uuid.New(), uuid.New()
	req := automation.ClaimRequest{MaxPerKey: 10, Lease: time.Minute}
	apply := func(evts ...cqrs.Event) {
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
	apply(
		&events.MerchantsSent{WorldID: world, TradeID: trade, Resources: support.Resources{100, 0, 0, 0}, MerchantCount: 1, DepartureTick: 100, ArrivalTick: 400},
		&events.Tick{WorldID: world, TickCount: 399},
	)
	if items, _ := list.Claim(t.Context(), req); len(items) != 0 {
		t.Fatalf("due before arrival: %+v", items)
	}
	apply(&events.Tick{WorldID: world, TickCount: 400})
	items, _ := list.Claim(t.Context(), req)
	if len(items) != 1 || items[0].Item.Phase != ToTarget {
		t.Fatalf("at arrival: %+v", items)
	}
	apply(&events.MerchantsArrived{WorldID: world, TradeID: trade}, &events.Tick{WorldID: world, TickCount: 699})
	if items, _ := list.Claim(t.Context(), req); len(items) != 0 {
		t.Fatalf("due before the return: %+v", items)
	}
	apply(&events.Tick{WorldID: world, TickCount: 700})
	items, _ = list.Claim(t.Context(), req)
	if len(items) != 1 || items[0].Item.Phase != Returning {
		t.Fatalf("at the return: %+v", items)
	}
	apply(&events.MerchantsReturned{WorldID: world, TradeID: trade})
	if items, _ := list.Claim(t.Context(), req); len(items) != 0 {
		t.Fatalf("still listed after the return: %+v", items)
	}
}
