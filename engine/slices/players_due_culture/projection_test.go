package players_due_culture

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"
	"time"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

func TestRateFollowsBuildingsAndDueNeedsAPoint(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	world, player, village := uuid.New(), uuid.New(), uuid.New()
	for _, e := range []cqrs.Event{
		&events.WorldCreated{WorldID: world, SpeedMultiplier: 2},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: player, VillageID: village},
		&events.VillageCreated{WorldID: world, VillageID: village, PlayerID: player, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, NewLevel: 1},
		&events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: support.Woodcutter, Slot: 1, NewLevel: 1},
		&events.Tick{WorldID: world, TickCount: 700},
	} {
		if err := handler.Handle(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	want := int64(support.CulturePointsPerDay(support.MainBuilding, 1)+support.CulturePointsPerDay(support.Woodcutter, 1)) * 2
	req := automation.ClaimRequest{MaxPerKey: 10, Lease: time.Minute}
	items, _ := list.Claim(t.Context(), req)
	// 6 points per day at 2x need 14400 seconds for a point: not yet due at 700.
	if len(items) != 0 {
		t.Fatalf("claimed too early: %+v", items)
	}
	if err := handler.Handle(t.Context(), &events.Tick{WorldID: world, TickCount: 20000}); err != nil {
		t.Fatal(err)
	}
	items, _ = list.Claim(t.Context(), req)
	if len(items) != 1 || items[0].Item.RatePerDay != want || items[0].Item.CurrentTick != 20000 {
		t.Fatalf("claimed = %+v, want rate %d", items, want)
	}
}
