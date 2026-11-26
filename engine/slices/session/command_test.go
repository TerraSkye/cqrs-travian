package session

import (
	"cqrs-travian/engine/events"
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
	// The capital's ID travels with the join: the village itself is
	// created in its own stream, which the world stream never sees.
	s := applyWriteEvents(
		&events.PlayerJoinedWorld{WorldID: testWorldID, PlayerID: testPlayerID, VillageID: testVillageID, Username: "sjoerd"},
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
