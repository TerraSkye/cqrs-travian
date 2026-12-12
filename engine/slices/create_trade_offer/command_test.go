package create_trade_offer

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var world, village, player, other, alliance = uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()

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

func offerCmd(offered int, offeredAmount int64, wanted int, wantedAmount int64) Command {
	return Command{WorldID: world, VillageID: village, PlayerID: player, Offered: offered, OfferedAmount: offeredAmount, Wanted: wanted, WantedAmount: wantedAmount, CurrentTick: 100}
}

func TestCreateTradeOffer(t *testing.T) {
	tests := []struct {
		name   string
		events []cqrs.Event
		cmd    Command
		err    error
	}{
		{"wood for clay", market(2), offerCmd(0, 600, 1, 500), nil},
		{"no marketplace", market(0), offerCmd(0, 100, 1, 100), ErrNoMarketplace},
		{"same resource", market(2), offerCmd(0, 100, 0, 100), ErrSameResource},
		{"nothing offered", market(2), offerCmd(0, 0, 1, 100), ErrNothingOffered},
		{"nothing wanted", market(2), offerCmd(0, 100, 1, 0), ErrNothingOffered},
		{"offering more than twice", market(2), offerCmd(0, 201, 1, 100), ErrRatio},
		{"asking more than twice", market(2), offerCmd(0, 100, 1, 201), ErrRatio},
		{"exactly twice", market(2), offerCmd(0, 200, 1, 100), nil},
		{"no such resource", market(2), offerCmd(4, 100, 1, 100), ErrInvalidResource},
		{"more than the stock", market(2), offerCmd(0, 751, 1, 500), ErrInsufficientResources},
		{"too few merchants", market(1), offerCmd(0, 600, 1, 500), ErrTooFewMerchants},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			evts, err := decide(apply(tt.events...), tt.cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err == nil {
				created := evts[0].(*events.TradeOfferCreated)
				if created.Offering[tt.cmd.Offered] != tt.cmd.OfferedAmount || created.Seeking[tt.cmd.Wanted] != tt.cmd.WantedAmount || created.Tick != 100 || created.OfferID == uuid.Nil {
					t.Errorf("created = %+v", created)
				}
				consumed := evts[1].(*events.ResourcesConsumed)
				if consumed.Amount != created.Offering || consumed.Tick != 100 {
					t.Errorf("consumed = %+v", consumed)
				}
			}
		})
	}
	if _, err := decide(apply(market(2)...), Command{WorldID: world, VillageID: village, PlayerID: other, Offered: 0, OfferedAmount: 1, Wanted: 1, WantedAmount: 1}); err != ErrNotVillageOwner {
		t.Errorf("other player: %v", err)
	}
}

func TestMerchantsNeededAndHeld(t *testing.T) {
	// 600 wood needs two Roman merchants (500 each).
	evts, err := decide(apply(market(3)...), offerCmd(0, 600, 1, 500))
	if err != nil || evts[0].(*events.TradeOfferCreated).MerchantCount != 2 {
		t.Fatalf("offer: %v, %v", evts, err)
	}
	s := apply(append(market(3), evts...)...)
	// One merchant is left: a second offer of 600 does not fit, 100 does.
	if _, err := decide(s, offerCmd(1, 600, 0, 500)); err != ErrTooFewMerchants {
		t.Errorf("while held: %v", err)
	}
	if _, err := decide(s, offerCmd(1, 100, 0, 100)); err != nil {
		t.Errorf("last merchant: %v", err)
	}
	// Cancelling frees them.
	offerID := evts[0].(*events.TradeOfferCreated).OfferID
	cancelled, err := decideCancel(s, CancelCommand{WorldID: world, VillageID: village, PlayerID: player, OfferID: offerID, CurrentTick: 200})
	if err != nil {
		t.Fatal(err)
	}
	back := cancelled[1].(*events.ResourcesReceived)
	if back.Amount != (support.Resources{600, 0, 0, 0}) || back.Tick != 200 || cancelled[0].(*events.TradeOfferCancelled).Tick != 200 {
		t.Errorf("cancelled = %+v, %+v", cancelled[0], back)
	}
	s = apply(append(append(market(3), evts...), cancelled...)...)
	if _, err := decide(s, offerCmd(1, 600, 0, 500)); err != nil {
		t.Errorf("after the cancel: %v", err)
	}
	if s.village.Balance[0] != 750 {
		t.Errorf("wood after the cancel = %d", s.village.Balance[0])
	}
}

func TestAcceptedOfferFreesTheHeldMerchants(t *testing.T) {
	evts, _ := decide(apply(market(2)...), offerCmd(0, 600, 1, 500))
	offerID := evts[0].(*events.TradeOfferCreated).OfferID
	s := apply(append(market(2), evts...)...)
	s = evolve(s, &cqrs.Envelope{Event: &events.TradeOfferAccepted{WorldID: world, OfferID: offerID, OfferingVillage: village}})
	if s.reserved != 0 {
		t.Errorf("reserved after the accept = %d", s.reserved)
	}
	if _, err := decideCancel(s, CancelCommand{WorldID: world, VillageID: village, PlayerID: player, OfferID: offerID}); err != ErrOfferNotFound {
		t.Errorf("cancel after the accept: %v", err)
	}
}

func TestCancelGuards(t *testing.T) {
	evts, _ := decide(apply(market(2)...), offerCmd(0, 100, 1, 100))
	offerID := evts[0].(*events.TradeOfferCreated).OfferID
	s := apply(append(market(2), evts...)...)
	if _, err := decideCancel(s, CancelCommand{WorldID: world, VillageID: village, PlayerID: other, OfferID: offerID}); err != ErrNotVillageOwner {
		t.Errorf("other player: %v", err)
	}
	if _, err := decideCancel(s, CancelCommand{WorldID: world, VillageID: village, PlayerID: player, OfferID: uuid.New()}); err != ErrOfferNotFound {
		t.Errorf("unknown offer: %v", err)
	}
}

func TestAllianceOnlyNeedsAnAlliance(t *testing.T) {
	cmd := offerCmd(0, 100, 1, 100)
	cmd.AllianceOnly = true
	evts, err := decide(apply(market(2)...), cmd)
	if err != nil || evts[0].(*events.TradeOfferCreated).AllianceOnly {
		t.Errorf("without an alliance: %+v, %v", evts[0], err)
	}
	cmd.AllianceID = alliance
	evts, err = decide(apply(market(2)...), cmd)
	if created := evts[0].(*events.TradeOfferCreated); err != nil || !created.AllianceOnly || created.AllianceID != alliance {
		t.Errorf("with an alliance: %+v, %v", evts[0], err)
	}
}

// The stock is settled to the command's tick.
func TestOfferStockSettlesToTheCommandTick(t *testing.T) {
	evts := market(2)
	evts[0].(*events.VillageCreated).ResourceFieldLayout = support.ResourceFieldLayout(3) // 8 wood per hour
	s := apply(evts...)
	cmd := offerCmd(0, 752, 1, 500) // 2 more wood than the village starts with
	cmd.CurrentTick = 0
	if _, err := decide(s, cmd); err != ErrInsufficientResources {
		t.Fatalf("at once: %v", err)
	}
	cmd.CurrentTick = 900
	out, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("after a quarter of an hour: %v", err)
	}
	if consumed := out[1].(*events.ResourcesConsumed); consumed.Tick != 900 {
		t.Errorf("ResourcesConsumed.Tick = %d, want 900", consumed.Tick)
	}
}
