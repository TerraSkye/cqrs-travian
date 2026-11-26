package culture_points

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func TestPointsAccrueFromTheRateOverTicks(t *testing.T) {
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
	apply(
		&events.WorldCreated{WorldID: world, SpeedMultiplier: 2},
		&events.Tick{WorldID: world, TickCount: 1},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: player, VillageID: village},
		&events.VillageCreated{WorldID: world, VillageID: village, PlayerID: player, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, NewLevel: 1},
	)
	rm, err := HandleQuery(t.Context(), Query{PlayerID: player})
	if err != nil {
		t.Fatal(err)
	}
	perDay := int64(support.CulturePointsPerDay(support.MainBuilding, 1)) * 2
	if rm.PerDay != perDay || rm.Total != 0 {
		t.Fatalf("before any time passed: %+v, want per day %d", rm, perDay)
	}
	// Half a day of ticks at that rate earns half the daily points.
	apply(&events.Tick{WorldID: world, TickCount: 1 + 43200})
	rm, _ = HandleQuery(t.Context(), Query{PlayerID: player})
	if rm.Total != perDay/2 {
		t.Errorf("after half a day: %d, want %d", rm.Total, perDay/2)
	}
	// A celebration adds its points at once.
	apply(&events.CelebrationCompleted{WorldID: world, VillageID: village, PlayerID: player, Type: support.SmallCelebration, CulturePoints: 500})
	rm, _ = HandleQuery(t.Context(), Query{PlayerID: player})
	if rm.Total != perDay/2+500 {
		t.Errorf("after the celebration: %d, want %d", rm.Total, perDay/2+500)
	}
}
