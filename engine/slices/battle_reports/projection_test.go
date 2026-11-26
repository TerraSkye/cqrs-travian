package battle_reports

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func TestBothPlayersGetTheReport(t *testing.T) {
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	world, a, b, pa, pb := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for _, e := range []cqrs.Event{
		&events.VillageCreated{WorldID: world, VillageID: a, PlayerID: pa, Name: "Rome"},
		&events.VillageCreated{WorldID: world, VillageID: b, PlayerID: pb, Name: "Gaulia"},
		&events.BattleResolved{WorldID: world, BattleID: uuid.New(), MovementID: uuid.New(), AttackerVillage: a, AttackerPlayer: pa, DefenderVillage: b, AttackerTroopsBefore: support.Troops{support.Legionnaire: 10}, AttackerTroopsAfter: support.Troops{support.Legionnaire: 7}, DefenderTroopsBefore: support.Troops{support.Phalanx: 5}, DefenderTroopsAfter: support.Troops{}, AttackerWon: true, ResourcesLooted: support.Resources{100, 50, 0, 0}, Raid: true, ResolvedTick: 900},
	} {
		if err := handler.Handle(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	mine, _ := HandleQuery(t.Context(), Query{PlayerID: pa})
	theirs, _ := HandleQuery(t.Context(), Query{PlayerID: pb})
	if len(mine.Data) != 1 || len(theirs.Data) != 1 || !mine.Data[0].AttackerSide || theirs.Data[0].AttackerSide {
		t.Fatalf("mine %+v theirs %+v", mine.Data, theirs.Data)
	}
	r := mine.Data[0]
	if r.Title() != "Rome raids Gaulia" || r.Attacker.Losses[support.Legionnaire] != 3 || r.Defender.Losses[support.Phalanx] != 5 || r.Loot[0] != 100 {
		t.Errorf("report = %+v", r)
	}
}
