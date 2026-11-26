package session

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/world"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	testWorldID   = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	testPlayerID  = uuid.MustParse("00000000-0000-0000-0000-000000000002")
	testVillageID = uuid.MustParse("00000000-0000-0000-0000-000000000003")
	testSessionID = uuid.MustParse("00000000-0000-0000-0000-000000000004")
)

func applyWriteEvents(evts ...cqrs.Event) writeState {
	s := initialWriteState()
	for _, e := range evts {
		s = evolveWrite(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func TestSwitchActiveVillage_HappyPath(t *testing.T) {
	s := applyWriteEvents(
		&events.PlayerJoinedWorld{WorldID: testWorldID, PlayerID: testPlayerID, Username: "sjoerd"},
		&events.VillageCreated{WorldID: testWorldID, PlayerID: testPlayerID, VillageID: testVillageID, IsCapital: true},
	)

	cmd := SwitchActiveVillageCommand{WorldID: testWorldID, Username: "sjoerd", SessionID: testSessionID, VillageID: testVillageID}
	evts, err := decideSwitch(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evts))
	}
	switched, ok := evts[0].(*events.ActiveVillageSwitched)
	if !ok {
		t.Fatalf("expected ActiveVillageSwitched, got %T", evts[0])
	}
	if switched.VillageID != testVillageID || switched.SessionID != testSessionID {
		t.Errorf("unexpected event: %+v", switched)
	}
}

func TestSwitchActiveVillage_SecondVillageViaVillageFounded(t *testing.T) {
	foundedVillageID := uuid.MustParse("00000000-0000-0000-0000-000000000005")
	s := applyWriteEvents(
		&events.PlayerJoinedWorld{WorldID: testWorldID, PlayerID: testPlayerID, Username: "sjoerd"},
		&events.VillageCreated{WorldID: testWorldID, PlayerID: testPlayerID, VillageID: testVillageID, IsCapital: true},
		&events.VillageFounded{WorldID: testWorldID, PlayerID: testPlayerID, VillageID: foundedVillageID},
	)

	cmd := SwitchActiveVillageCommand{WorldID: testWorldID, Username: "sjoerd", SessionID: testSessionID, VillageID: foundedVillageID}
	_, err := decideSwitch(s, cmd)
	if err != nil {
		t.Fatalf("expected no error switching to a founded village, got %v", err)
	}
}

func TestSwitchActiveVillage_Guard_UnknownPlayer(t *testing.T) {
	s := initialWriteState()
	cmd := SwitchActiveVillageCommand{WorldID: testWorldID, Username: "ghost", SessionID: testSessionID, VillageID: testVillageID}
	_, err := decideSwitch(s, cmd)
	if err != ErrUnknownPlayer {
		t.Fatalf("expected ErrUnknownPlayer, got %v", err)
	}
}

func TestSwitchActiveVillage_Guard_VillageNotOwned(t *testing.T) {
	otherPlayerID := uuid.MustParse("00000000-0000-0000-0000-000000000009")
	s := applyWriteEvents(
		&events.PlayerJoinedWorld{WorldID: testWorldID, PlayerID: testPlayerID, Username: "sjoerd"},
		&events.VillageCreated{WorldID: testWorldID, PlayerID: otherPlayerID, VillageID: testVillageID, IsCapital: true},
	)

	cmd := SwitchActiveVillageCommand{WorldID: testWorldID, Username: "sjoerd", SessionID: testSessionID, VillageID: testVillageID}
	_, err := decideSwitch(s, cmd)
	if err != ErrVillageNotOwned {
		t.Fatalf("expected ErrVillageNotOwned, got %v", err)
	}
}

func TestSwitchActiveVillage_Guard_UnknownVillage(t *testing.T) {
	s := applyWriteEvents(
		&events.PlayerJoinedWorld{WorldID: testWorldID, PlayerID: testPlayerID, Username: "sjoerd"},
	)

	cmd := SwitchActiveVillageCommand{WorldID: testWorldID, Username: "sjoerd", SessionID: testSessionID, VillageID: testVillageID}
	_, err := decideSwitch(s, cmd)
	if err != ErrVillageNotOwned {
		t.Fatalf("expected ErrVillageNotOwned, got %v", err)
	}
}

// projectionScenario exercises the read-side projection directly (not
// through the event bus), verifying session creation defaults to the
// capital village and that switching updates it.
func TestProjection_LoginDefaultsToCapitalThenSwitches(t *testing.T) {
	// isolate from other tests / package-level state
	active_session.sessions = make(map[uuid.UUID]active_session.sessionInfo)
	active_session.capitalVillage = make(map[string]uuid.UUID)
	active_session.playerUsername = make(map[uuid.UUID]string)

	p := &active_session.Projector{}
	ctx := t.Context()

	_ = p.onPlayerJoinedWorld(ctx, &events.PlayerJoinedWorld{WorldID: testWorldID, PlayerID: testPlayerID, Username: "sjoerd"})
	_ = p.onVillageCreated(ctx, &events.VillageCreated{WorldID: testWorldID, PlayerID: testPlayerID, VillageID: testVillageID, IsCapital: true, Coordinate: world.Coordinate{}})
	_ = p.onPlayerLoggedIn(ctx, &events.PlayerLoggedIn{WorldID: testWorldID, Username: "sjoerd", SessionID: testSessionID})

	rm, err := active_session.HandleGetSessionQuery(ctx, active_session.GetSessionQuery{SessionID: testSessionID})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !rm.Found || rm.ActiveVillageID != testVillageID {
		t.Fatalf("expected session defaulted to capital village, got %+v", rm)
	}

	otherVillageID := uuid.MustParse("00000000-0000-0000-0000-000000000006")
	_ = p.onActiveVillageSwitched(ctx, &events.ActiveVillageSwitched{WorldID: testWorldID, Username: "sjoerd", SessionID: testSessionID, VillageID: otherVillageID})

	rm, err = active_session.HandleGetSessionQuery(ctx, active_session.GetSessionQuery{SessionID: testSessionID})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rm.ActiveVillageID != otherVillageID {
		t.Fatalf("expected active village switched, got %+v", rm)
	}
}

// TestProjection_LoginBeforeVillageCreated_Backfills reproduces the real
// ordering seen in production: PlayerLoggedIn is dispatched directly by the
// welcome/login/discord_auth screens, while VillageCreated only arrives once
// join_verified_users reacts (asynchronously, via the event bus) to
// UserAccountVerified. The session must still end up pointing at the
// capital village once it shows up, not stay uuid.Nil forever.
func TestProjection_LoginBeforeVillageCreated_Backfills(t *testing.T) {
	active_session.sessions = make(map[uuid.UUID]active_session.sessionInfo)
	active_session.capitalVillage = make(map[string]uuid.UUID)
	active_session.playerUsername = make(map[uuid.UUID]string)

	p := &active_session.Projector{}
	ctx := t.Context()

	_ = p.onPlayerLoggedIn(ctx, &events.PlayerLoggedIn{WorldID: testWorldID, Username: "sjoerd", SessionID: testSessionID})

	rm, err := active_session.HandleGetSessionQuery(ctx, active_session.GetSessionQuery{SessionID: testSessionID})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !rm.Found || rm.ActiveVillageID != uuid.Nil {
		t.Fatalf("expected session found with no active village yet, got %+v", rm)
	}

	_ = p.onPlayerJoinedWorld(ctx, &events.PlayerJoinedWorld{WorldID: testWorldID, PlayerID: testPlayerID, Username: "sjoerd"})
	_ = p.onVillageCreated(ctx, &events.VillageCreated{WorldID: testWorldID, PlayerID: testPlayerID, VillageID: testVillageID, IsCapital: true})

	rm, err = active_session.HandleGetSessionQuery(ctx, active_session.GetSessionQuery{SessionID: testSessionID})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rm.ActiveVillageID != testVillageID {
		t.Fatalf("expected session backfilled with capital village, got %+v", rm)
	}
}
