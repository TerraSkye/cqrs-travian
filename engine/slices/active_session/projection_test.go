package active_session

import (
	"cqrs-travian/engine/events"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	testWorldID   = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	testVillageID = uuid.MustParse("00000000-0000-0000-0000-000000000002")
	testPlayerID  = uuid.MustParse("00000000-0000-0000-0000-000000000003")
	testSessionID = uuid.MustParse("00000000-0000-0000-0000-000000000005")
)

func apply(t *testing.T, evts ...cqrs.Event) {
	t.Helper()
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	for _, e := range evts {
		if err := handler.Handle(t.Context(), e); err != nil {
			t.Fatalf("Handle(%T): %v", e, err)
		}
	}
}

func session(t *testing.T) *SessionReadModel {
	t.Helper()
	rm, err := HandleGetSessionQuery(t.Context(), GetSessionQuery{SessionID: testSessionID})
	if err != nil {
		t.Fatal(err)
	}
	return rm
}

// A login defaults to the capital village; switching changes it.
func TestLoginDefaultsToCapitalThenSwitches(t *testing.T) {
	apply(t,
		&events.PlayerJoinedWorld{WorldID: testWorldID, PlayerID: testPlayerID, Username: "sjoerd"},
		&events.VillageCreated{WorldID: testWorldID, PlayerID: testPlayerID, VillageID: testVillageID, IsCapital: true},
		&events.PlayerLoggedIn{WorldID: testWorldID, Username: "sjoerd", SessionID: testSessionID},
	)
	if rm := session(t); !rm.Found || rm.ActiveVillageID != testVillageID {
		t.Fatalf("session = %+v, want the capital", rm)
	}
	other := uuid.MustParse("00000000-0000-0000-0000-000000000006")
	apply(t,
		&events.PlayerJoinedWorld{WorldID: testWorldID, PlayerID: testPlayerID, Username: "sjoerd"},
		&events.VillageCreated{WorldID: testWorldID, PlayerID: testPlayerID, VillageID: testVillageID, IsCapital: true},
		&events.PlayerLoggedIn{WorldID: testWorldID, Username: "sjoerd", SessionID: testSessionID},
		&events.ActiveVillageSwitched{WorldID: testWorldID, Username: "sjoerd", SessionID: testSessionID, VillageID: other},
	)
	if rm := session(t); rm.ActiveVillageID != other {
		t.Fatalf("session = %+v, want the other village", rm)
	}
}

// PlayerLoggedIn can arrive before the capital exists (the login screen
// dispatches at once, the village follows from the join automation); the
// session must be backfilled once the capital shows up.
func TestLoginBeforeVillageCreatedIsBackfilled(t *testing.T) {
	apply(t, &events.PlayerLoggedIn{WorldID: testWorldID, Username: "sjoerd", SessionID: testSessionID})
	if rm := session(t); !rm.Found || rm.ActiveVillageID != uuid.Nil {
		t.Fatalf("session = %+v, want found without a village", rm)
	}
	apply(t,
		&events.PlayerLoggedIn{WorldID: testWorldID, Username: "sjoerd", SessionID: testSessionID},
		&events.PlayerJoinedWorld{WorldID: testWorldID, PlayerID: testPlayerID, Username: "sjoerd"},
		&events.VillageCreated{WorldID: testWorldID, PlayerID: testPlayerID, VillageID: testVillageID, IsCapital: true},
	)
	if rm := session(t); rm.ActiveVillageID != testVillageID {
		t.Fatalf("session = %+v, want backfilled with the capital", rm)
	}
}
