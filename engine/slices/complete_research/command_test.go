package complete_research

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

func TestCompleteResearch_HappyPath(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID},
		&events.ResearchStarted{VillageID: testVillageID, TroopType: support.TroopType(2)},
	)

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, TroopType: support.TroopType(2)}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evts))
	}
	if _, ok := evts[0].(*events.ResearchCompleted); !ok {
		t.Fatalf("expected ResearchCompleted, got %T", evts[0])
	}
}

func TestCompleteResearch_Idempotent(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID},
		&events.ResearchStarted{VillageID: testVillageID, TroopType: support.TroopType(2)},
		&events.ResearchCompleted{VillageID: testVillageID, TroopType: support.TroopType(2)},
	)

	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, TroopType: support.TroopType(2)}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error (idempotent no-op), got %v", err)
	}
	if evts != nil {
		t.Fatalf("expected no events, got %v", evts)
	}
}

func TestCompleteResearch_Guard_VillageNotFound(t *testing.T) {
	s := initialState()
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, TroopType: support.TroopType(2)}
	_, err := decide(s, cmd)
	if err != ErrVillageNotFound {
		t.Fatalf("expected ErrVillageNotFound, got %v", err)
	}
}

func TestCompleteResearch_Guard_NoActiveResearch(t *testing.T) {
	s := applyEvents(&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID})
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, TroopType: support.TroopType(2)}
	_, err := decide(s, cmd)
	if err != ErrNoActiveResearch {
		t.Fatalf("expected ErrNoActiveResearch, got %v", err)
	}
}

func TestCompleteResearch_Guard_MismatchedTroopType(t *testing.T) {
	s := applyEvents(
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID},
		&events.ResearchStarted{VillageID: testVillageID, TroopType: support.TroopType(3)},
	)
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, TroopType: support.TroopType(2)}
	_, err := decide(s, cmd)
	if err != ErrNoActiveResearch {
		t.Fatalf("expected ErrNoActiveResearch, got %v", err)
	}
}
