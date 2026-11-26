package create_village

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

func TestCreateVillage_HappyPath(t *testing.T) {
	evts, err := decide(applyEvents(), Command{WorldID: testWorldID, VillageID: testVillageID, Name: "test's village", IsCapital: true})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) < 2 {
		t.Fatalf("expected VillageCreated and the Main Building first, got %d events", len(evts))
	}
	if mb, ok := evts[1].(*events.BuildingCompleted); !ok || mb.BuildingType != support.MainBuilding || mb.Slot != support.MainBuildingSlot || mb.NewLevel != 1 {
		t.Fatalf("expected a level 1 Main Building on slot %d, got %+v", support.MainBuildingSlot, evts[1])
	}
	created, ok := evts[0].(*events.VillageCreated)
	if !ok {
		t.Fatalf("expected *events.VillageCreated, got %T", evts[0])
	}
	if created.VillageID != testVillageID || !created.IsCapital {
		t.Errorf("unexpected event %+v", created)
	}
}

func TestCreateVillage_AlreadyCreatedIsNoOp(t *testing.T) {
	s := applyEvents(&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID})

	evts, err := decide(s, Command{WorldID: testWorldID, VillageID: testVillageID})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 0 {
		t.Fatalf("expected no events, got %d", len(evts))
	}
}
