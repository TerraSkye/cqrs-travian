package complete_troop_upgrade

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	testWorldID   = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	testVillageID = uuid.MustParse("00000000-0000-0000-0000-000000000002")
)

func applyEvents(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func TestCompleteTroopUpgrade_HappyPath_Weapon(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID},
		&events.TroopUpgradeStarted{VillageID: testVillageID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade, ToLevel: 1},
	)

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade, NewLevel: 1}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evts))
	}
	completed, ok := evts[0].(*events.TroopUpgradeCompleted)
	if !ok {
		t.Fatalf("expected TroopUpgradeCompleted, got %T", evts[0])
	}
	if completed.NewLevel != 1 || completed.UpgradeType != support.WeaponUpgrade {
		t.Errorf("unexpected event: %+v", completed)
	}
}

func TestCompleteTroopUpgrade_WeaponAndArmorIndependent(t *testing.T) {
	// Both upgrades active simultaneously; completing weapon should not
	// affect armor's active state.
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID},
		&events.TroopUpgradeStarted{VillageID: testVillageID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade, ToLevel: 1},
		&events.TroopUpgradeStarted{VillageID: testVillageID, TroopType: support.TroopType(1), UpgradeType: support.ArmorUpgrade, ToLevel: 1},
	)

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade, NewLevel: 1}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evts))
	}

	// Armor upgrade should still be completable afterwards
	s = evolve(s, &cqrs.Envelope{Event: evts[0]})
	cmd2 := Command{WorldID: testWorldID, VillageID: testVillageID, TroopType: support.TroopType(1), UpgradeType: support.ArmorUpgrade, NewLevel: 1}
	evts2, err := decide(s, cmd2)
	if err != nil {
		t.Fatalf("expected no error for armor completion, got %v", err)
	}
	if len(evts2) != 1 {
		t.Fatalf("expected 1 event for armor completion, got %d", len(evts2))
	}
}

func TestCompleteTroopUpgrade_Idempotent(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID},
		&events.TroopUpgradeStarted{VillageID: testVillageID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade, ToLevel: 1},
		&events.TroopUpgradeCompleted{VillageID: testVillageID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade, NewLevel: 1},
	)

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade, NewLevel: 1}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error (idempotent no-op), got %v", err)
	}
	if evts != nil {
		t.Fatalf("expected no events, got %v", evts)
	}
}

func TestCompleteTroopUpgrade_Guard_VillageNotFound(t *testing.T) {
	s := initialState()
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade, NewLevel: 1}
	_, err := decide(s, cmd)
	if err != ErrVillageNotFound {
		t.Fatalf("expected ErrVillageNotFound, got %v", err)
	}
}

func TestCompleteTroopUpgrade_Guard_NoActiveUpgrade(t *testing.T) {
	s := applyEvents(&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID})
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade, NewLevel: 1}
	_, err := decide(s, cmd)
	if err != ErrNoActiveUpgrade {
		t.Fatalf("expected ErrNoActiveUpgrade, got %v", err)
	}
}

func TestCompleteTroopUpgrade_Guard_MismatchedTroopType(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID},
		&events.TroopUpgradeStarted{VillageID: testVillageID, TroopType: support.TroopType(2), UpgradeType: support.WeaponUpgrade, ToLevel: 1},
	)
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade, NewLevel: 1}
	_, err := decide(s, cmd)
	if err != ErrNoActiveUpgrade {
		t.Fatalf("expected ErrNoActiveUpgrade, got %v", err)
	}
}
