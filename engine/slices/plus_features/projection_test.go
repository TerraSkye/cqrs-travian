package plus_features

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func TestFeaturesRunUntilTheirTick(t *testing.T) {
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	world, player := uuid.New(), uuid.New()
	apply := func(evts ...cqrs.Event) {
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}

	rm, err := HandleQuery(t.Context(), Query{PlayerID: player})
	if err != nil || rm.Data.Active(support.PlusAccount) || rm.Data.ProductionBonus() != [4]int{} {
		t.Fatalf("unknown player: %+v, %v", rm, err)
	}

	apply(
		&events.Tick{WorldID: world, TickCount: 100},
		&events.PlusAccountActivated{WorldID: world, PlayerID: player, Feature: support.PlusAccount, ActivatedTick: 100, ExpiresTick: 700},
		&events.PlusAccountActivated{WorldID: world, PlayerID: player, Feature: support.CropBonus, ActivatedTick: 100, ExpiresTick: 300},
	)
	rm, _ = HandleQuery(t.Context(), Query{PlayerID: player})
	if !rm.Data.Active(support.PlusAccount) || !rm.Data.Active(support.CropBonus) || rm.Data.Active(support.WoodBonus) {
		t.Fatalf("at tick 100: %+v", rm.Data)
	}
	if rm.Data.TicksLeft(support.CropBonus) != 200 || rm.Data.ProductionBonus() != [4]int{0, 0, 0, 25} {
		t.Errorf("at tick 100: left %d, bonus %v", rm.Data.TicksLeft(support.CropBonus), rm.Data.ProductionBonus())
	}

	apply(&events.Tick{WorldID: world, TickCount: 300})
	rm, _ = HandleQuery(t.Context(), Query{PlayerID: player})
	if rm.Data.Active(support.CropBonus) || !rm.Data.Active(support.PlusAccount) || rm.Data.TicksLeft(support.CropBonus) != 0 {
		t.Errorf("at tick 300 the crop bonus has run out: %+v", rm.Data)
	}

	apply(&events.WorldEnded{WorldID: world})
	rm, _ = HandleQuery(t.Context(), Query{PlayerID: player})
	if rm.Data.Active(support.PlusAccount) {
		t.Errorf("after the world ended: %+v", rm.Data)
	}
}
