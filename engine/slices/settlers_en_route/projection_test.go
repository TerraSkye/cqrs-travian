package settlers_en_route

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"
	"time"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

func TestPartyIsDueAtArrival(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	world, player, source, target := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for _, event := range []cqrs.Event{
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: player, Username: "ann"},
		&events.VillageCreated{WorldID: world, VillageID: source, PlayerID: player, Tribe: support.Gual, SpeedMultiplier: 2},
		&events.TroopsSent{WorldID: world, MovementID: uuid.New(), FromVillageID: source, ToVillageID: target, ToX: 3, ToY: -4, Troops: support.Troops{support.GaulSettler: 3}, MovementType: support.MovementSettle, ArrivalTick: 200},
		&events.Tick{WorldID: world, TickCount: 199},
	} {
		if err := handler.Handle(t.Context(), event); err != nil {
			t.Fatalf("Handle(%T): %v", event, err)
		}
	}
	req := automation.ClaimRequest{MaxPerKey: 10, Lease: time.Minute}
	if items, _ := list.Claim(t.Context(), req); len(items) != 0 {
		t.Fatalf("claimed before arrival: %+v", items)
	}
	if err := handler.Handle(t.Context(), &events.Tick{WorldID: world, TickCount: 200}); err != nil {
		t.Fatal(err)
	}
	items, _ := list.Claim(t.Context(), req)
	if len(items) != 1 {
		t.Fatalf("claimed = %+v", items)
	}
	p := items[0].Item
	if p.Username != "ann" || p.Tribe != support.Gual || p.Speed != 2 || p.NewVillageID != target || p.Target.X() != 3 || p.Target.Y() != -4 || p.Phase != ToTarget {
		t.Errorf("party = %+v", p)
	}
	// Once the village exists the party is gone.
	if err := handler.Handle(t.Context(), &events.VillageCreated{WorldID: world, VillageID: target, PlayerID: player}); err != nil {
		t.Fatal(err)
	}
	if items, _ := list.Claim(t.Context(), req); len(items) != 0 {
		t.Errorf("party still listed after the village was created")
	}
}

func TestPartyTurnsBackAndIsHome(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	world, player, source, target, movement := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	req := automation.ClaimRequest{MaxPerKey: 10, Lease: time.Minute}
	apply := func(evts ...cqrs.Event) {
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
	apply(
		&events.VillageCreated{WorldID: world, VillageID: source, PlayerID: player, Tribe: support.Roman},
		&events.TroopsSent{WorldID: world, MovementID: movement, FromVillageID: source, ToVillageID: target, Troops: support.Troops{support.RomanSettler: 3}, MovementType: support.MovementSettle, DepartureTick: 100, ArrivalTick: 200},
		&events.Tick{WorldID: world, TickCount: 200},
	)
	items, _ := list.Claim(t.Context(), req)
	if len(items) != 1 || items[0].Item.Phase != ToTarget || items[0].Item.CurrentTick != 200 {
		t.Fatalf("claimed = %+v", items)
	}
	apply(&events.SettlersTurnedBack{WorldID: world, MovementID: movement, VillageID: source, NewVillageID: target, Troops: support.Troops{support.RomanSettler: 3}, TurnedBackTick: 200, ArrivalTick: 300}, &events.Tick{WorldID: world, TickCount: 299})
	if items, _ := list.Claim(t.Context(), req); len(items) != 0 {
		t.Fatalf("due before home: %+v", items)
	}
	apply(&events.Tick{WorldID: world, TickCount: 300})
	items, _ = list.Claim(t.Context(), req)
	if len(items) != 1 || items[0].Item.Phase != Returning || items[0].Item.SourceVillageID != source {
		t.Fatalf("returning = %+v", items)
	}
	apply(&events.TroopsReturned{WorldID: world, MovementID: movement, VillageID: source, Troops: support.Troops{support.RomanSettler: 3}})
	if items, _ := list.Claim(t.Context(), req); len(items) != 0 {
		t.Errorf("still listed after the return")
	}
}
