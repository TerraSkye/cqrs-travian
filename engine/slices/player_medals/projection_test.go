package player_medals

import (
	"testing"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
)

func TestMedalsNewestFirst(t *testing.T) {
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	world, a, b := uuid.New(), uuid.New(), uuid.New()
	h := NewProjector()
	for _, e := range []*events.MedalsAwarded{
		{WorldID: world, Week: 1, Medals: []events.Medal{{ID: 1, PlayerID: a, Category: 1, Place: 1}, {ID: 2, PlayerID: b, Category: 1, Place: 2}}},
		{WorldID: world, Week: 2, Medals: []events.Medal{{ID: 3, PlayerID: a, Category: 2, Place: 4}}, AllianceMedals: []events.Medal{{ID: 1, AllianceID: b, Category: 1, Place: 1}}},
	} {
		if err := h.Handle(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	rm, _ := HandleQuery(t.Context(), Query{PlayerID: a})
	if len(rm.Data) != 2 || rm.Data[0].ID != 3 || rm.Data[0].Week != 2 || rm.Data[1].ID != 1 {
		t.Errorf("a's medals %+v", rm.Data)
	}
	if rm, _ := HandleAllianceQuery(t.Context(), AllianceQuery{AllianceID: b}); len(rm.Data) != 1 || rm.Data[0].Week != 2 {
		t.Errorf("the alliance's medals %+v", rm.Data)
	}
	if err := h.Handle(t.Context(), &events.WorldEnded{WorldID: world}); err != nil {
		t.Fatal(err)
	}
	if rm, _ := HandleQuery(t.Context(), Query{PlayerID: b}); len(rm.Data) != 0 {
		t.Errorf("after the world ended: %+v", rm.Data)
	}
}
