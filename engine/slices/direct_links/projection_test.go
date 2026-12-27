package direct_links

import (
	"testing"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
)

func TestDirectLinksReadModel(t *testing.T) {
	Reset(t.Context())
	h := NewProjector()
	w, ann := uuid.New(), uuid.New()
	links := []events.DirectLink{{Pos: 1, Name: "Map", URL: "/w/karte"}}
	if err := h.Handle(t.Context(), &events.DirectLinksSaved{WorldID: w, PlayerID: ann, Links: links}); err != nil {
		t.Fatal(err)
	}
	got, _ := HandleQuery(t.Context(), Query{PlayerID: ann})
	if len(got.Data) != 1 || got.Data[0] != links[0] {
		t.Fatalf("links %+v", got.Data)
	}
	got.Data[0].Name = "changed by the reader"
	if again, _ := HandleQuery(t.Context(), Query{PlayerID: ann}); again.Data[0].Name != "Map" {
		t.Error("the reader changed the read model")
	}
	h.Handle(t.Context(), &events.WorldEnded{WorldID: w})
	if got, _ := HandleQuery(t.Context(), Query{PlayerID: ann}); len(got.Data) != 0 {
		t.Errorf("after the world ended: %+v", got.Data)
	}
}
