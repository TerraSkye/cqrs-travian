package starving_villages

import (
	"testing"
	"time"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

func TestAVillageIsDueWhileItStarves(t *testing.T) {
	list := NewTodoList()
	def := NewProjection(list)
	wid, vid, player := uuid.New(), uuid.New(), uuid.New()
	handle := func(evts ...cqrs.Event) {
		for _, e := range evts {
			if err := def.Handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
	claim := func() []Village {
		claimed, err := list.Claim(t.Context(), automation.ClaimRequest{MaxPerKey: 10, Lease: time.Nanosecond})
		if err != nil {
			t.Fatal(err)
		}
		var out []Village
		for _, c := range claimed {
			out = append(out, c.Item)
		}
		time.Sleep(time.Microsecond) // past the lease
		return out
	}
	handle(
		&events.VillageCreated{WorldID: wid, VillageID: vid, PlayerID: player, Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3), SpeedMultiplier: 1},
		&events.TroopTrainingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), TroopType: support.Legionnaire, Amount: 200},
		&events.Tick{WorldID: wid, TickCount: 3600},
	)
	if got := claim(); len(got) != 0 {
		t.Fatalf("due with crop in the granary: %+v", got)
	}
	handle(&events.Tick{WorldID: wid, TickCount: 16200})
	got := claim()
	if len(got) != 1 || got[0].VillageID != vid || got[0].CurrentTick != 16200 {
		t.Fatalf("claimed %+v", got)
	}
	v := got[0].Economy
	v.Settle(16200)
	handle(&events.TroopsStarved{WorldID: wid, VillageID: vid, Own: support.Troops{support.Legionnaire: v.Owed}, Tick: 16200})
	if got := claim(); len(got) != 0 {
		t.Errorf("due again right after starving: %+v", got)
	}
	// The Plus crop bonus is side-loaded into the claim.
	handle(
		&events.PlusAccountActivated{WorldID: wid, PlayerID: player, Feature: support.CropBonus, ActivatedTick: 16200, ExpiresTick: 999999},
		&events.Tick{WorldID: wid, TickCount: 30000},
	)
	if got := claim(); len(got) != 1 || got[0].ProductionBonus[3] != support.PlusProductionBonusPercent {
		t.Errorf("claimed with the bonus: %+v", got)
	}
}
