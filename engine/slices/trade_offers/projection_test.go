package trade_offers

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func TestOffersAsTheViewerSeesThem(t *testing.T) {
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	worldID, ann, bob, alliance := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	annVillage, bobVillage, mine := uuid.New(), uuid.New(), uuid.New()
	near, far, allianceOffer, own := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	apply := func(evts ...cqrs.Event) {
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
	apply(
		&events.WorldCreated{WorldID: worldID, MapSize: 400, SpeedMultiplier: 1},
		&events.PlayerJoinedWorld{WorldID: worldID, PlayerID: ann, Username: "ann"},
		&events.PlayerJoinedWorld{WorldID: worldID, PlayerID: bob, Username: "bob"},
		&events.VillageCreated{WorldID: worldID, VillageID: annVillage, PlayerID: ann, Name: "Ann's", Coordinate: world.NewCoordinate(0, 8)},
		&events.VillageCreated{WorldID: worldID, VillageID: bobVillage, PlayerID: bob, Name: "Bob's", Coordinate: world.NewCoordinate(0, 40)},
		&events.VillageCreated{WorldID: worldID, VillageID: mine, PlayerID: uuid.New(), Name: "Mine", Coordinate: world.NewCoordinate(0, 0)},
		// Bob, 40 fields away, offers first; Ann's offer is 8 fields away.
		&events.TradeOfferCreated{WorldID: worldID, OfferID: far, VillageID: bobVillage, PlayerID: bob, Offering: support.Resources{0, 0, 0, 1000}, Seeking: support.Resources{0, 0, 600, 0}, MerchantCount: 2, Tick: 10},
		&events.TradeOfferCreated{WorldID: worldID, OfferID: near, VillageID: annVillage, PlayerID: ann, Offering: support.Resources{600, 0, 0, 0}, Seeking: support.Resources{0, 500, 0, 0}, MerchantCount: 2, Tick: 20},
		&events.TradeOfferCreated{WorldID: worldID, OfferID: allianceOffer, VillageID: annVillage, PlayerID: ann, Offering: support.Resources{100, 0, 0, 0}, Seeking: support.Resources{0, 100, 0, 0}, MerchantCount: 1, AllianceOnly: true, AllianceID: alliance, Tick: 30},
		&events.TradeOfferCreated{WorldID: worldID, OfferID: own, VillageID: mine, Offering: support.Resources{100, 0, 0, 0}, Seeking: support.Resources{0, 100, 0, 0}, MerchantCount: 1, Tick: 40},
	)
	viewer := Viewer{VillageID: mine, Coordinate: world.NewCoordinate(0, 0), Tribe: support.Roman, Stock: support.Resources{750, 750, 750, 750}, MerchantsAvailable: 1, MerchantCapacity: 500}
	rm, err := HandleQuery(t.Context(), Query{WorldID: worldID, Viewer: viewer})
	if err != nil {
		t.Fatal(err)
	}
	if len(rm.Offers) != 2 || rm.Offers[0].OfferID != near || rm.Offers[1].OfferID != far {
		t.Fatalf("offers = %+v", rm.Offers)
	}
	first := rm.Offers[0]
	// Romans do 8 fields in half an hour; 500 clay fits one merchant.
	if first.Player != "ann" || first.Village != "Ann's" || first.TravelSeconds != 1800 || first.MerchantsNeeded != 1 || first.Status != CanAccept || first.Offered != 0 || first.OfferedAmount != 600 || first.Wanted != 1 || first.WantedAmount != 500 {
		t.Errorf("first = %+v", first)
	}
	if first.TileID != world.NewWorld(801).Id(world.NewCoordinate(0, 8)) {
		t.Errorf("tile id = %d", first.TileID)
	}
	// Bob wants 600 iron: two of the viewer's merchants, it has one.
	if second := rm.Offers[1]; second.TravelSeconds != 9000 || second.MerchantsNeeded != 2 || second.Status != NotEnoughMerchants {
		t.Errorf("second = %+v", second)
	}
	// Short of clay, Ann's offer cannot be paid.
	poor := viewer
	poor.Stock[1] = 499
	rm, _ = HandleQuery(t.Context(), Query{WorldID: worldID, Viewer: poor})
	if rm.Offers[0].Status != NotEnoughResources {
		t.Errorf("poor = %+v", rm.Offers[0])
	}
	// A member of the alliance sees the alliance-only offer too.
	member := viewer
	member.AllianceID = alliance
	rm, _ = HandleQuery(t.Context(), Query{WorldID: worldID, Viewer: member})
	if len(rm.Offers) != 3 || rm.Offers[1].OfferID != allianceOffer {
		t.Errorf("member sees = %+v", rm.Offers)
	}
	// The own offers table and the merchants they hold.
	ownRM, err := HandleOwnQuery(t.Context(), OwnQuery{VillageID: annVillage})
	if err != nil || len(ownRM.Offers) != 2 || ownRM.Offers[0].OfferID != near || ownRM.MerchantsReserved != 3 {
		t.Fatalf("own = %+v, %v", ownRM, err)
	}
	if r := ownRM.Offers[0].Ratio(); r < 0.83 || r > 0.84 {
		t.Errorf("ratio = %v", r)
	}
	// Accepted and cancelled offers leave the list.
	apply(
		&events.TradeOfferAccepted{WorldID: worldID, OfferID: near, OfferingVillage: annVillage, AcceptingVillage: mine},
		&events.TradeOfferCancelled{WorldID: worldID, OfferID: far, VillageID: bobVillage},
	)
	rm, _ = HandleQuery(t.Context(), Query{WorldID: worldID, Viewer: viewer})
	if len(rm.Offers) != 0 {
		t.Errorf("after accept and cancel = %+v", rm.Offers)
	}
	apply(&events.WorldEnded{WorldID: worldID})
	if gone, _ := HandleOwnQuery(t.Context(), OwnQuery{VillageID: mine}); len(gone.Offers) != 0 {
		t.Errorf("after the world ended = %+v", gone.Offers)
	}
}

func TestMaximumTransportTimeHidesOffers(t *testing.T) {
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	worldID, village, mine := uuid.New(), uuid.New(), uuid.New()
	apply := func(evts ...cqrs.Event) {
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
	// 30 fields away; Teuton merchants need 2.5 hours, Gauls 1.25.
	apply(
		&events.WorldCreated{WorldID: worldID, MapSize: 400},
		&events.VillageCreated{WorldID: worldID, VillageID: village, Coordinate: world.NewCoordinate(30, 0)},
		&events.TradeOfferCreated{WorldID: worldID, OfferID: uuid.New(), VillageID: village, Offering: support.Resources{100, 0, 0, 0}, Seeking: support.Resources{0, 100, 0, 0}, MerchantCount: 1, MaxHours: 2},
	)
	teuton := Viewer{VillageID: mine, Tribe: support.Teutons, Stock: support.Resources{750, 750, 750, 750}, MerchantsAvailable: 1, MerchantCapacity: 1000}
	rm, _ := HandleQuery(t.Context(), Query{WorldID: worldID, Viewer: teuton})
	if len(rm.Offers) != 0 {
		t.Errorf("teuton sees = %+v", rm.Offers)
	}
	gaul := teuton
	gaul.Tribe = support.Gual
	rm, _ = HandleQuery(t.Context(), Query{WorldID: worldID, Viewer: gaul})
	if len(rm.Offers) != 1 || rm.Offers[0].TravelSeconds != 4500 {
		t.Errorf("gaul sees = %+v", rm.Offers)
	}
	if empty, err := HandleQuery(t.Context(), Query{WorldID: uuid.New(), Viewer: gaul}); err != nil || len(empty.Offers) != 0 {
		t.Errorf("unknown world = %+v, %v", empty, err)
	}
}
