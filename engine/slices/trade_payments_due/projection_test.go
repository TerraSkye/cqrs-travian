package trade_payments_due

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"
	"time"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

func TestPaymentIsDueUntilTheMerchantsLeave(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	world, offerer, acceptor, trade := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	req := automation.ClaimRequest{MaxPerKey: 10, Lease: time.Minute}
	apply := func(evts ...cqrs.Event) {
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
	apply(&events.TradeOfferAccepted{
		WorldID: world, OfferID: uuid.New(), AcceptingVillage: acceptor, OfferingVillage: offerer,
		PaymentTradeID: trade, Payment: support.Resources{0, 500, 0, 0}, PaymentMerchants: 1, PaymentArrivalTick: 2800, Tick: 1000,
	})
	items, _ := list.Claim(t.Context(), req)
	if len(items) != 1 {
		t.Fatalf("due: %+v", items)
	}
	p := items[0].Item
	if p.TradeID != trade || p.VillageID != acceptor || p.ToVillageID != offerer || p.Resources != (support.Resources{0, 500, 0, 0}) || p.MerchantCount != 1 || p.DepartureTick != 1000 || p.ArrivalTick != 2800 {
		t.Errorf("payment = %+v", p)
	}
	// Another trade's departure does not settle it.
	apply(&events.MerchantsSent{WorldID: world, TradeID: uuid.New(), FromVillageID: acceptor})
	if left := list.todo.Items(); len(left) != 1 {
		t.Fatalf("after another trade left: %+v", left)
	}
	apply(&events.MerchantsSent{WorldID: world, TradeID: trade, FromVillageID: acceptor, ToVillageID: offerer})
	if left := list.todo.Items(); len(left) != 0 {
		t.Fatalf("still due after the merchants left: %+v", left)
	}
	apply(&events.TradeOfferAccepted{WorldID: world, AcceptingVillage: acceptor, OfferingVillage: offerer, PaymentTradeID: uuid.New(), Tick: 1000})
	apply(&events.WorldEnded{WorldID: world})
	if items, _ := list.Claim(t.Context(), req); len(items) != 0 {
		t.Fatalf("still due after the world ended: %+v", items)
	}
}
