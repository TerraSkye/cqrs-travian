package start_troop_upgrade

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
	testPlayerID  = uuid.MustParse("00000000-0000-0000-0000-000000000003")
	otherPlayerID = uuid.MustParse("00000000-0000-0000-0000-000000000004")
)

func applyEvents(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

// TroopType 1 is Roman's basic unit (no research needed).
func villageReadyForTroop1() state {
	return applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Tribe: support.Roman},
		&events.BuildingCompleted{BuildingType: support.Blacksmith, NewLevel: 5},
		&events.BuildingCompleted{BuildingType: support.Armoury, NewLevel: 5},
		&events.BuildingCompleted{BuildingType: support.Warehouse, Slot: 20, NewLevel: 20},
		&events.BuildingCompleted{BuildingType: support.Granary, Slot: 21, NewLevel: 20},
		&events.ResourcesReceived{Amount: support.Resources{20000, 20000, 20000, 20000}},
	)
}

func TestStartTroopUpgrade_HappyPath_Weapon(t *testing.T) {
	s := villageReadyForTroop1()
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade, CurrentTick: 10}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 2 {
		t.Fatalf("expected 2 events, got %d", len(evts))
	}
	started, ok := evts[0].(*events.TroopUpgradeStarted)
	if !ok {
		t.Fatalf("expected TroopUpgradeStarted, got %T", evts[0])
	}
	if started.UpgradeType != support.WeaponUpgrade {
		t.Errorf("expected weapon upgrade type")
	}
	if started.FromLevel != 0 || started.ToLevel != 1 {
		t.Errorf("expected level 0->1, got %d->%d", started.FromLevel, started.ToLevel)
	}
}

func TestStartTroopUpgrade_HappyPath_Armor_IndependentFromWeapon(t *testing.T) {
	s := villageReadyForTroop1()
	// A weapon upgrade in progress should not block an armor upgrade
	s = evolve(s, &cqrs.Envelope{Event: &events.TroopUpgradeStarted{TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade}})

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(1), UpgradeType: support.ArmorUpgrade, CurrentTick: 10}
	_, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error (independent queues), got %v", err)
	}
}

func TestStartTroopUpgrade_Guard_VillageNotFound(t *testing.T) {
	s := initialState()
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade}
	_, err := decide(s, cmd)
	if err != ErrVillageNotFound {
		t.Fatalf("expected ErrVillageNotFound, got %v", err)
	}
}

func TestStartTroopUpgrade_Guard_NotVillageOwner(t *testing.T) {
	s := villageReadyForTroop1()
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: otherPlayerID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade}
	_, err := decide(s, cmd)
	if err != ErrNotVillageOwner {
		t.Fatalf("expected ErrNotVillageOwner, got %v", err)
	}
}

func TestStartTroopUpgrade_Guard_InvalidTroopType_ExpansionUnit(t *testing.T) {
	s := villageReadyForTroop1()
	// TroopType 9 (Chief) has no upgrade table
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(9), UpgradeType: support.WeaponUpgrade}
	_, err := decide(s, cmd)
	if err != ErrInvalidTroopType {
		t.Fatalf("expected ErrInvalidTroopType, got %v", err)
	}
}

func TestStartTroopUpgrade_Guard_WrongTribe(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Tribe: support.Teutons},
		&events.BuildingCompleted{BuildingType: support.Blacksmith, NewLevel: 5},
	)
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade}
	_, err := decide(s, cmd)
	if err != ErrWrongTribe {
		t.Fatalf("expected ErrWrongTribe, got %v", err)
	}
}

func TestStartTroopUpgrade_Guard_NotResearched(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Tribe: support.Roman},
		&events.BuildingCompleted{BuildingType: support.Blacksmith, NewLevel: 5},
		&events.BuildingCompleted{BuildingType: support.Warehouse, Slot: 20, NewLevel: 20},
		&events.BuildingCompleted{BuildingType: support.Granary, Slot: 21, NewLevel: 20},
		&events.ResourcesReceived{Amount: support.Resources{20000, 20000, 20000, 20000}},
	)
	// TroopType 2 requires research (not the tribe's basic unit)
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(2), UpgradeType: support.WeaponUpgrade}
	_, err := decide(s, cmd)
	if err != ErrNotResearched {
		t.Fatalf("expected ErrNotResearched, got %v", err)
	}
}

func TestStartTroopUpgrade_Guard_UpgradeCapReached(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Tribe: support.Roman},
		&events.BuildingCompleted{BuildingType: support.Blacksmith, NewLevel: 0}, // Blacksmith not built
		&events.BuildingCompleted{BuildingType: support.Warehouse, Slot: 20, NewLevel: 20},
		&events.BuildingCompleted{BuildingType: support.Granary, Slot: 21, NewLevel: 20},
		&events.ResourcesReceived{Amount: support.Resources{20000, 20000, 20000, 20000}},
	)
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade}
	_, err := decide(s, cmd)
	if err != ErrUpgradeCapReached {
		t.Fatalf("expected ErrUpgradeCapReached, got %v", err)
	}
}

func TestStartTroopUpgrade_Guard_UpgradeAlreadyInProgress(t *testing.T) {
	s := villageReadyForTroop1()
	s = evolve(s, &cqrs.Envelope{Event: &events.TroopUpgradeStarted{TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade}})

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade}
	_, err := decide(s, cmd)
	if err != ErrUpgradeAlreadyInProgress {
		t.Fatalf("expected ErrUpgradeAlreadyInProgress, got %v", err)
	}
}

func TestStartTroopUpgrade_Guard_InsufficientResources(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Tribe: support.Roman},
		&events.BuildingCompleted{BuildingType: support.Blacksmith, NewLevel: 5},
	)
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade}
	_, err := decide(s, cmd)
	if err != ErrInsufficientResources {
		t.Fatalf("expected ErrInsufficientResources, got %v", err)
	}
}

// The stock is settled to the command's tick.
func TestStartTroopUpgrade_StockSettlesToTheCommandTick(t *testing.T) {
	cost, _, _ := support.TroopUpgradeCost(support.TroopType(1), 0)
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3)}, // 8 wood per hour
		&events.BuildingCompleted{BuildingType: support.Blacksmith, NewLevel: 5},
		&events.BuildingCompleted{BuildingType: support.Warehouse, Slot: 20, NewLevel: 20},
		&events.BuildingCompleted{BuildingType: support.Granary, Slot: 21, NewLevel: 20},
		&events.ResourcesReceived{Amount: support.Resources{20000, 20000, 20000, 20000}},
	)
	// Leave 8 wood short of the cost: an hour's growth covers it.
	s = evolve(s, &cqrs.Envelope{Event: &events.ResourcesConsumed{Amount: support.Resources{s.village.Balance[0] - cost[0] + 8, 0, 0, 0}}})
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(1), UpgradeType: support.WeaponUpgrade, CurrentTick: 1800}
	if _, err := decide(s, cmd); err != ErrInsufficientResources {
		t.Fatalf("after half an hour: %v", err)
	}
	cmd.CurrentTick = 3600
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("after an hour: %v", err)
	}
	if consumed := evts[1].(*events.ResourcesConsumed); consumed.Tick != 3600 {
		t.Errorf("ResourcesConsumed.Tick = %d, want 3600", consumed.Tick)
	}
}
