package send_resources

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var world, village, target, player, other = uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()

func apply(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func market(level int) []cqrs.Event {
	evts := []cqrs.Event{&events.VillageCreated{WorldID: world, VillageID: village, PlayerID: player, Tribe: support.Roman}}
	if level > 0 {
		evts = append(evts, &events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Marketplace, Slot: 20, NewLevel: level})
	}
	return evts
}

func send(res support.Resources) Command {
	return Command{WorldID: world, VillageID: village, PlayerID: player, ToVillageID: target, Resources: res, Distance: 8, CurrentTick: 100}
}

func TestSendResources(t *testing.T) {
	tests := []struct {
		name   string
		events []cqrs.Event
		cmd    Command
		err    error
	}{
		{"two merchants", market(2), send(support.Resources{500, 300, 0, 0}), nil},
		{"no marketplace", market(0), send(support.Resources{100, 0, 0, 0}), ErrNoMarketplace},
		{"too few merchants", market(1), send(support.Resources{500, 300, 0, 0}), ErrTooFewMerchants},
		{"more than the stock", market(2), send(support.Resources{800, 0, 0, 0}), ErrInsufficientResources},
		{"nothing", market(2), send(support.Resources{}), ErrNothingToSend},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			evts, err := decide(apply(tt.events...), tt.cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err == nil {
				sent := evts[0].(*events.MerchantsSent)
				// 8 fields at 16 per hour: half an hour.
				if sent.MerchantCount != 2 || sent.ArrivalTick != 100+1800 {
					t.Errorf("sent = %+v", sent)
				}
			}
		})
	}
	if _, err := decide(apply(market(2)...), Command{WorldID: world, VillageID: village, PlayerID: other, ToVillageID: target, Resources: support.Resources{1, 0, 0, 0}, Distance: 1}); err != ErrNotVillageOwner {
		t.Errorf("other player: %v", err)
	}
	same := send(support.Resources{1, 0, 0, 0})
	same.ToVillageID = village
	if _, err := decide(apply(market(2)...), same); err != ErrSameVillage {
		t.Errorf("same village: %v", err)
	}
}

func TestMerchantsAreBusyUntilTheyReturn(t *testing.T) {
	s := apply(market(2)...)
	evts, _ := decide(s, send(support.Resources{600, 0, 0, 0}))
	sent := evts[0].(*events.MerchantsSent)
	s = apply(append(market(2), evts...)...)
	if _, err := decide(s, send(support.Resources{100, 0, 0, 0})); err != ErrTooFewMerchants {
		t.Fatalf("while away: %v", err)
	}
	ret, err := decideReturn(s, ReturnCommand{WorldID: world, VillageID: village, TradeID: sent.TradeID})
	if err != nil || ret[0].(*events.MerchantsReturned).MerchantCount != 2 {
		t.Fatalf("return: %v, %v", ret, err)
	}
	s = evolve(s, &cqrs.Envelope{Event: ret[0]})
	if _, err := decide(s, send(support.Resources{100, 0, 0, 0})); err != nil {
		t.Errorf("after return: %v", err)
	}
	if again, _ := decideReturn(s, ReturnCommand{WorldID: world, VillageID: village, TradeID: sent.TradeID}); again != nil {
		t.Errorf("returned twice")
	}
}

func TestDeliverIsIdempotent(t *testing.T) {
	s := apply(&events.VillageCreated{WorldID: world, VillageID: target, PlayerID: other})
	cmd := DeliverCommand{WorldID: world, VillageID: target, FromVillageID: village, TradeID: uuid.New(), Resources: support.Resources{100, 0, 0, 0}, MerchantCount: 1}
	evts, err := decideDeliver(s, cmd)
	if err != nil || len(evts) != 2 || evts[1].(*events.ResourcesReceived).Amount[0] != 100 {
		t.Fatalf("deliver: %v, %v", evts, err)
	}
	s = evolve(s, &cqrs.Envelope{Event: evts[0]})
	if again, _ := decideDeliver(s, cmd); again != nil {
		t.Errorf("delivered twice")
	}
}
