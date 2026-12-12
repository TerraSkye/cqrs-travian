package start_research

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

// TroopType 2 (Roman) requires Academy>=1 && Armoury>=1.
func villageReadyForTroop2() state {
	return applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Tribe: support.Roman},
		&events.BuildingCompleted{BuildingType: support.Academy, NewLevel: 1},
		&events.BuildingCompleted{BuildingType: support.Armoury, NewLevel: 1},
		// Room for the research's cost: a big Warehouse and Granary, then a delivery.
		&events.BuildingCompleted{BuildingType: support.Warehouse, Slot: 20, NewLevel: 20},
		&events.BuildingCompleted{BuildingType: support.Granary, Slot: 21, NewLevel: 20},
		&events.ResourcesReceived{Amount: support.Resources{1000, 1000, 1000, 1000}},
	)
}

func TestStartResearch_HappyPath(t *testing.T) {
	s := villageReadyForTroop2()
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(2), CurrentTick: 100}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 2 {
		t.Fatalf("expected 2 events, got %d", len(evts))
	}

	started, ok := evts[0].(*events.ResearchStarted)
	if !ok {
		t.Fatalf("expected ResearchStarted, got %T", evts[0])
	}
	if started.StartTick != 100 {
		t.Errorf("expected StartTick 100, got %d", started.StartTick)
	}
	if started.EndTick <= started.StartTick {
		t.Errorf("expected EndTick after StartTick, got %d", started.EndTick)
	}
	if started.Cost[0] != 700 {
		t.Errorf("expected wood cost 700, got %d", started.Cost[0])
	}

	if _, ok := evts[1].(*events.ResourcesConsumed); !ok {
		t.Fatalf("expected ResourcesConsumed, got %T", evts[1])
	}
}

func TestStartResearch_Guard_VillageNotFound(t *testing.T) {
	s := initialState()
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(2)}
	_, err := decide(s, cmd)
	if err != ErrVillageNotFound {
		t.Fatalf("expected ErrVillageNotFound, got %v", err)
	}
}

func TestStartResearch_Guard_NotVillageOwner(t *testing.T) {
	s := villageReadyForTroop2()
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: otherPlayerID, TroopType: support.TroopType(2)}
	_, err := decide(s, cmd)
	if err != ErrNotVillageOwner {
		t.Fatalf("expected ErrNotVillageOwner, got %v", err)
	}
}

func TestStartResearch_Guard_InvalidTroopType_NoResearchNeeded(t *testing.T) {
	s := villageReadyForTroop2()
	// TroopType 1 (Legionnaire) requires no research
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(1)}
	_, err := decide(s, cmd)
	if err != ErrInvalidTroopType {
		t.Fatalf("expected ErrInvalidTroopType, got %v", err)
	}
}

func TestStartResearch_Guard_WrongTribe(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Tribe: support.Teutons},
		&events.BuildingCompleted{BuildingType: support.Academy, NewLevel: 1},
		&events.BuildingCompleted{BuildingType: support.Armoury, NewLevel: 1},
	)
	// TroopType 2 belongs to Roman, not Teutons
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(2)}
	_, err := decide(s, cmd)
	if err != ErrWrongTribe {
		t.Fatalf("expected ErrWrongTribe, got %v", err)
	}
}

func TestStartResearch_Guard_AlreadyResearched(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Tribe: support.Roman},
		&events.BuildingCompleted{BuildingType: support.Academy, NewLevel: 1},
		&events.BuildingCompleted{BuildingType: support.Armoury, NewLevel: 1},
		&events.ResearchStarted{TroopType: support.TroopType(2)},
		&events.ResearchCompleted{TroopType: support.TroopType(2)},
	)
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(2)}
	_, err := decide(s, cmd)
	if err != ErrAlreadyResearched {
		t.Fatalf("expected ErrAlreadyResearched, got %v", err)
	}
}

func TestStartResearch_Guard_ResearchAlreadyInProgress(t *testing.T) {
	s := villageReadyForTroop2()
	s = evolve(s, &cqrs.Envelope{Event: &events.ResearchStarted{TroopType: support.TroopType(3)}})
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(2)}
	_, err := decide(s, cmd)
	if err != ErrResearchAlreadyInProgress {
		t.Fatalf("expected ErrResearchAlreadyInProgress, got %v", err)
	}
}

func TestStartResearch_Guard_RequirementsNotMet(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Tribe: support.Roman},
		&events.BuildingCompleted{BuildingType: support.Academy, NewLevel: 1},
		// Armoury never built
	)
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(2)}
	_, err := decide(s, cmd)
	if err != ErrRequirementsNotMet {
		t.Fatalf("expected ErrRequirementsNotMet, got %v", err)
	}
}

func TestStartResearch_Guard_InsufficientResources(t *testing.T) {
	s := villageReadyForTroop2()
	s = evolve(s, &cqrs.Envelope{Event: &events.ResourcesConsumed{Amount: support.Resources{750, 750, 750, 750}}})
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(2)}
	_, err := decide(s, cmd)
	if err != ErrInsufficientResources {
		t.Fatalf("expected ErrInsufficientResources, got %v", err)
	}
}

// The stock is settled to the command's tick.
func TestStartResearch_StockSettlesToTheCommandTick(t *testing.T) {
	cost, _, _ := support.ResearchCost(support.TroopType(2))
	village := &events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3)} // 8 wood per hour
	s := applyEvents(
		village,
		&events.BuildingCompleted{BuildingType: support.Academy, NewLevel: 1},
		&events.BuildingCompleted{BuildingType: support.Armoury, NewLevel: 1},
		&events.BuildingCompleted{BuildingType: support.Warehouse, Slot: 20, NewLevel: 20},
		&events.BuildingCompleted{BuildingType: support.Granary, Slot: 21, NewLevel: 20},
		&events.ResourcesReceived{Amount: support.Resources{10000, 10000, 10000, 10000}},
	)
	// Leave 8 wood short of the cost: an hour's growth covers it.
	s = evolve(s, &cqrs.Envelope{Event: &events.ResourcesConsumed{Amount: support.Resources{s.village.Balance[0] - cost[0] + 8, 0, 0, 0}}})
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, TroopType: support.TroopType(2), CurrentTick: 1800}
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
