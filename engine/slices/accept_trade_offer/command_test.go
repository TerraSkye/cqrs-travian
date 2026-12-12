package accept_trade_offer

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var world, offerer, acceptor, offerID, alliance = uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()

func apply(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

// offered is a Roman village offering 600 wood for 500 clay with two
// merchants; maxHours 0 is no limit.
func offered(maxHours int, allianceOnly bool) []cqrs.Event {
	created := &events.TradeOfferCreated{
		WorldID: world, OfferID: offerID, VillageID: offerer,
		Offering: support.Resources{600, 0, 0, 0}, Seeking: support.Resources{0, 500, 0, 0},
		MerchantCount: 2, MaxHours: maxHours, AllianceOnly: allianceOnly,
	}
	if allianceOnly {
		created.AllianceID = alliance
	}
	return []cqrs.Event{
		&events.VillageCreated{WorldID: world, VillageID: offerer, Tribe: support.Roman},
		created,
	}
}

// accept is a Gaul village 12 fields away with 750 of everything, three
// free merchants carrying 750 each, in no alliance.
func accept() Command {
	return Command{
		WorldID: world, VillageID: offerer, OfferID: offerID,
		AcceptingVillageID: acceptor, AcceptingPlayerID: uuid.New(), AcceptingTribe: support.Gual,
		AcceptorStock: support.Resources{750, 750, 750, 750}, AcceptorMerchantsAvailable: 3, AcceptorMerchantCapacity: 750,
		Distance: 12, CurrentTick: 1000,
	}
}

func TestAcceptTradeOffer(t *testing.T) {
	ownVillage := accept()
	ownVillage.AcceptingVillageID = offerer
	poor := accept()
	poor.AcceptorStock = support.Resources{750, 499, 750, 750}
	noMerchants := accept()
	noMerchants.AcceptorMerchantsAvailable = 0
	unknown := accept()
	unknown.OfferID = uuid.New()
	inAlliance := accept()
	inAlliance.AcceptorAllianceID = alliance
	noDistance := accept()
	noDistance.Distance = 0

	tests := []struct {
		name   string
		events []cqrs.Event
		cmd    Command
		err    error
	}{
		{"accepted", offered(0, false), accept(), nil},
		{"unknown offer", offered(0, false), unknown, ErrOfferNotFound},
		{"own village", offered(0, false), ownVillage, ErrOwnVillage},
		{"not enough resources", offered(0, false), poor, ErrInsufficientResources},
		{"not enough merchants", offered(0, false), noMerchants, ErrTooFewMerchants},
		{"alliance only, no alliance", offered(0, true), accept(), ErrAllianceOnly},
		{"alliance only, member", offered(0, true), inAlliance, nil},
		// Gauls do 12 fields in half an hour: a one-hour limit holds.
		{"within the maximum time", offered(1, false), accept(), nil},
		{"no distance", offered(0, false), noDistance, ErrInvalidDistance},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			evts, err := decide(apply(tt.events...), tt.cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err != nil {
				return
			}
			accepted := evts[0].(*events.TradeOfferAccepted)
			sent := evts[1].(*events.MerchantsSent)
			// The acceptor's Gauls (24/h) take 30 minutes, the offerer's
			// Romans (16/h) 45.
			if accepted.PaymentArrivalTick != 1000+1800 || accepted.Payment != (support.Resources{0, 500, 0, 0}) || accepted.PaymentMerchants != 1 || accepted.Tick != 1000 {
				t.Errorf("accepted = %+v", accepted)
			}
			if accepted.DeliveryTick != 1000+2700 || sent.ArrivalTick != accepted.DeliveryTick || sent.TradeID != accepted.OfferTradeID {
				t.Errorf("delivery = %+v, %+v", accepted, sent)
			}
			if sent.FromVillageID != offerer || sent.ToVillageID != acceptor || sent.Resources != (support.Resources{600, 0, 0, 0}) || sent.MerchantCount != 2 || sent.DepartureTick != 1000 {
				t.Errorf("sent = %+v", sent)
			}
		})
	}
}

func TestMaximumTransportTime(t *testing.T) {
	// A Teuton acceptor (12 fields per hour) 30 fields away travels 2.5
	// hours: a two-hour limit refuses, three hours allow.
	cmd := accept()
	cmd.AcceptingTribe = support.Teutons
	cmd.Distance = 30
	if _, err := decide(apply(offered(2, false)...), cmd); err != ErrTooFar {
		t.Errorf("two hours: %v", err)
	}
	if _, err := decide(apply(offered(3, false)...), cmd); err != nil {
		t.Errorf("three hours: %v", err)
	}
	// A fast world shortens the trip in ticks: at 5x the 2.5 hours are 30
	// minutes of real time, within one hour.
	fast := apply(&events.VillageCreated{WorldID: world, VillageID: offerer, Tribe: support.Roman, SpeedMultiplier: 5}, offered(1, false)[1])
	if _, err := decide(fast, cmd); err != nil {
		t.Errorf("fast world: %v", err)
	}
}

func TestOfferCanBeAcceptedOnce(t *testing.T) {
	evts, err := decide(apply(offered(0, false)...), accept())
	if err != nil {
		t.Fatal(err)
	}
	s := apply(append(offered(0, false), evts...)...)
	if _, err := decide(s, accept()); err != ErrOfferNotFound {
		t.Errorf("second accept: %v", err)
	}
	cancelled := apply(append(offered(0, false), &events.TradeOfferCancelled{WorldID: world, OfferID: offerID, VillageID: offerer})...)
	if _, err := decide(cancelled, accept()); err != ErrOfferNotFound {
		t.Errorf("after the cancel: %v", err)
	}
}

func TestPayIsIdempotent(t *testing.T) {
	s := apply(&events.VillageCreated{WorldID: world, VillageID: acceptor, Tribe: support.Gual})
	cmd := PayCommand{WorldID: world, VillageID: acceptor, OfferID: offerID, TradeID: uuid.New(), ToVillageID: offerer, Resources: support.Resources{0, 500, 0, 0}, MerchantCount: 1, DepartureTick: 1000, ArrivalTick: 2800}
	evts, err := decidePay(s, cmd)
	if err != nil || len(evts) != 2 {
		t.Fatalf("pay: %v, %v", evts, err)
	}
	sent := evts[0].(*events.MerchantsSent)
	consumed := evts[1].(*events.ResourcesConsumed)
	if sent.TradeID != cmd.TradeID || sent.FromVillageID != acceptor || sent.ToVillageID != offerer || sent.ArrivalTick != 2800 || consumed.Amount != cmd.Resources || consumed.Tick != 1000 {
		t.Errorf("sent = %+v, consumed = %+v", sent, consumed)
	}
	s = evolve(s, &cqrs.Envelope{Event: sent})
	if again, _ := decidePay(s, cmd); again != nil {
		t.Errorf("paid twice")
	}
	if _, err := decidePay(initialState(), cmd); err != ErrVillageNotFound {
		t.Errorf("no village: %v", err)
	}
}
