package player_notes

import (
	"testing"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
)

func TestNotesReadModel(t *testing.T) {
	Reset(t.Context())
	h := NewProjector()
	w, ann := uuid.New(), uuid.New()
	h.Handle(t.Context(), &events.PlayerNotesSaved{WorldID: w, PlayerID: ann, Text: "one"})
	h.Handle(t.Context(), &events.PlayerNotesSaved{WorldID: w, PlayerID: ann, Text: "two"})
	if got, _ := HandleQuery(t.Context(), Query{PlayerID: ann}); got.Text != "two" {
		t.Errorf("notes %q", got.Text)
	}
	h.Handle(t.Context(), &events.WorldEnded{WorldID: w})
	if got, _ := HandleQuery(t.Context(), Query{PlayerID: ann}); got.Text != "" {
		t.Errorf("after the world ended: %q", got.Text)
	}
}
