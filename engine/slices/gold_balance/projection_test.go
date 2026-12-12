package gold_balance

import (
	"cqrs-travian/engine/events"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func TestBalanceSumsPurchasesAndSpendsAcrossStreams(t *testing.T) {
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	world, player, village := uuid.New(), uuid.New(), uuid.New()
	apply := func(evts ...cqrs.Event) {
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}

	rm, err := HandleQuery(t.Context(), Query{PlayerID: player})
	if err != nil || rm.Data.Gold != 0 || len(rm.Data.Entries) != 0 {
		t.Fatalf("unknown player: %+v, %v", rm, err)
	}

	apply(
		&events.GoldPurchased{WorldID: world, PlayerID: player, Amount: 60, TransactionID: "t1", Package: "Package A", Tick: 5},
		// Spent on the village's stream by finish_construction.
		&events.GoldSpent{WorldID: world, PlayerID: player, VillageID: village, Amount: 2, Purpose: "Finish construction", Tick: 7},
		// Spent on the player's stream by activate_plus.
		&events.GoldSpent{WorldID: world, PlayerID: player, Amount: 10, Purpose: "Plus Account", Tick: 9},
	)
	rm, _ = HandleQuery(t.Context(), Query{PlayerID: player})
	if rm.Data.Gold != 48 || rm.Data.Purchased != 60 || rm.Data.Spent != 12 {
		t.Fatalf("balance: %+v", rm.Data)
	}
	if len(rm.Data.Entries) != 3 || rm.Data.Entries[0].Balance != 60 || rm.Data.Entries[1].Balance != 58 || rm.Data.Entries[2].Balance != 48 {
		t.Fatalf("statement: %+v", rm.Data.Entries)
	}
	if rm.Data.Entries[0].Description != "Package A" || rm.Data.Entries[1].VillageID != village || rm.Data.Entries[2].Amount != -10 {
		t.Errorf("entries: %+v", rm.Data.Entries)
	}

	apply(&events.WorldEnded{WorldID: world})
	rm, _ = HandleQuery(t.Context(), Query{PlayerID: player})
	if rm.Data.Gold != 0 || len(rm.Data.Entries) != 0 {
		t.Errorf("after the world ended: %+v", rm.Data)
	}
}
