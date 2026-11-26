package player_villages

import (
	"cqrs-travian/engine/events"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func TestVillagesPerPlayer(t *testing.T) {
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	world, player, other := uuid.New(), uuid.New(), uuid.New()
	for _, event := range []cqrs.Event{
		&events.VillageCreated{WorldID: world, VillageID: uuid.New(), PlayerID: player, Name: "first", IsCapital: true},
		&events.VillageCreated{WorldID: world, VillageID: uuid.New(), PlayerID: player, Name: "second"},
		&events.VillageCreated{WorldID: world, VillageID: uuid.New(), PlayerID: other, Name: "theirs"},
	} {
		if err := handler.Handle(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	rm, err := HandleQuery(t.Context(), Query{PlayerID: player})
	if err != nil || len(rm.Data) != 2 || rm.Data[0].Name != "first" || !rm.Data[0].IsCapital || rm.Data[1].Name != "second" {
		t.Fatalf("villages = %+v, %v", rm.Data, err)
	}
}
