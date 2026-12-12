package oases

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
)

func TestTheReadModelFollowsTheOasis(t *testing.T) {
	t.Cleanup(func() { _ = Reset(context.Background()) })
	_ = Reset(context.Background())
	p := &projector{}
	wid, oid := uuid.New(), uuid.New()
	_ = p.onTick(context.Background(), &events.Tick{WorldID: wid, TickCount: 10})
	_ = p.onOasisAnimalsSpawned(context.Background(), &events.OasisAnimalsSpawned{WorldID: wid, OasisID: oid, Animals: support.Troops{support.Rat: 12}, TileID: 9, X: 1, Y: 2, Layout: 4, Speed: 2, Tick: 10})
	mu.RLock()
	o := oases[oid]
	mu.RUnlock()
	if o == nil || o.CurrentTick != 10 || o.Coordinate.X() != 1 || o.Layout != 4 || o.AnimalsNow()[support.Rat] != 12 || o.StockNow() != (support.Resources{800, 800, 800, 800}) {
		t.Fatalf("oasis = %+v", o)
	}
	_ = p.onOasisRaided(context.Background(), &events.OasisRaided{WorldID: wid, OasisID: oid, MovementID: uuid.New(), AnimalsKilled: support.Troops{support.Rat: 10}, Animals: support.Troops{support.Rat: 2}, Stock: support.Resources{0, 0, 0, 0}, Tick: 20})
	// Half an hour later at speed 2: 40 of each resource, the animals as
	// they were left.
	_ = p.onTick(context.Background(), &events.Tick{WorldID: wid, TickCount: 20 + 1800})
	if o.Raids != 1 || o.AnimalsNow()[support.Rat] != 2 || o.StockNow() != (support.Resources{40, 40, 40, 40}) {
		t.Errorf("after the raid: %+v animals %v stock %v", o, o.AnimalsNow(), o.StockNow())
	}
	// A regrowth period later the rats grew by the average roll (17) and
	// the spiders and boars appeared.
	_ = p.onTick(context.Background(), &events.Tick{WorldID: wid, TickCount: 20 + support.NatureRegrowthSeconds})
	if got := o.AnimalsNow(); got[support.Rat] != 19 || got[support.Spider] != 12 || got[support.WildBoar] != 4 {
		t.Errorf("regrown: %v", got)
	}
	_ = p.onWorldEnded(context.Background(), &events.WorldEnded{WorldID: wid})
	mu.RLock()
	left := len(oases)
	mu.RUnlock()
	if left != 0 {
		t.Errorf("world ended, %d oases left", left)
	}
}
