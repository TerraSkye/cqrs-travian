package rename_village

import (
	"errors"
	"testing"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func TestRenamingAVillage(t *testing.T) {
	owner, vid := uuid.New(), uuid.New()
	s := evolve(initialState(), &cqrs.Envelope{Event: &events.VillageCreated{VillageID: vid, PlayerID: owner, Name: "Old"}})
	evts, err := decide(s, Command{VillageID: vid, PlayerID: owner, Name: "  New town "})
	if err != nil {
		t.Fatal(err)
	}
	e := evts[0].(*events.VillageRenamed)
	if e.OldName != "Old" || e.NewName != "New town" {
		t.Errorf("event %+v", e)
	}
	s = evolve(s, &cqrs.Envelope{Event: e})
	for _, name := range []string{"New town", "   "} {
		if again, err := decide(s, Command{VillageID: vid, PlayerID: owner, Name: name}); again != nil || err != nil {
			t.Errorf("%q: %v %v", name, again, err)
		}
	}
	if _, err := decide(s, Command{VillageID: vid, PlayerID: uuid.New(), Name: "Mine"}); !errors.Is(err, ErrNotOwner) {
		t.Errorf("stranger: %v", err)
	}
	if _, err := decide(s, Command{VillageID: vid, PlayerID: owner, Name: "0123456789012345678901234567890"}); !errors.Is(err, ErrNameTooLong) {
		t.Errorf("long: %v", err)
	}
	// The conqueror owns it now.
	conqueror := uuid.New()
	s = evolve(s, &cqrs.Envelope{Event: &events.VillageConquered{VillageID: vid, NewOwnerID: conqueror}})
	if evts, err := decide(s, Command{VillageID: vid, PlayerID: conqueror, Name: "Taken"}); err != nil || len(evts) != 1 {
		t.Errorf("conqueror: %v %v", evts, err)
	}
}
