package found_village

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func TestSettlersTurnBackAndComeHome(t *testing.T) {
	s := applyEvents(village(10, 3)...)
	evts, err := decide(s, command(testPlayerID, 3, 4))
	if err != nil {
		t.Fatal(err)
	}
	sent := evts[0].(*events.TroopsSent)
	s = evolve(s, &cqrs.Envelope{Event: sent})
	if s.settlers != 0 || s.expansionsUsed != 1 {
		t.Fatalf("after sending: settlers %d, expansions %d", s.settlers, s.expansionsUsed)
	}
	// Not home yet: they cannot be put back.
	if _, err := decideReturn(s, ReturnCommand{WorldID: testWorldID, VillageID: testVillageID, MovementID: sent.MovementID}); err != ErrPartyNotFound {
		t.Errorf("return before turning back: %v", err)
	}
	// The tile was taken: they turn back and get home after the same time.
	travel := sent.ArrivalTick - sent.DepartureTick
	back, err := decideTurnBack(s, TurnBackCommand{WorldID: testWorldID, VillageID: testVillageID, MovementID: sent.MovementID, CurrentTick: sent.ArrivalTick})
	if err != nil || len(back) != 1 {
		t.Fatalf("turn back: %v, %v", back, err)
	}
	turned := back[0].(*events.SettlersTurnedBack)
	if turned.ArrivalTick != sent.ArrivalTick+travel || turned.Troops[support.RomanSettler] != 3 || turned.NewVillageID != sent.ToVillageID {
		t.Errorf("SettlersTurnedBack = %+v", turned)
	}
	s = evolve(s, &cqrs.Envelope{Event: turned})
	if again, _ := decideTurnBack(s, TurnBackCommand{WorldID: testWorldID, VillageID: testVillageID, MovementID: sent.MovementID}); again != nil {
		t.Errorf("turned back twice")
	}
	ret, err := decideReturn(s, ReturnCommand{WorldID: testWorldID, VillageID: testVillageID, MovementID: sent.MovementID})
	if err != nil || len(ret) != 1 {
		t.Fatalf("return: %v, %v", ret, err)
	}
	returned := ret[0].(*events.TroopsReturned)
	if returned.Troops[support.RomanSettler] != 3 || returned.MovementID != sent.MovementID {
		t.Errorf("TroopsReturned = %+v", returned)
	}
	s = evolve(s, &cqrs.Envelope{Event: returned})
	if s.settlers != 3 || s.expansionsUsed != 0 {
		t.Errorf("after the return: settlers %d, expansions %d", s.settlers, s.expansionsUsed)
	}
	if again, _ := decideReturn(s, ReturnCommand{WorldID: testWorldID, VillageID: testVillageID, MovementID: sent.MovementID}); again != nil {
		t.Errorf("returned twice")
	}
	// The slot is free again: they can be sent out once more.
	if _, err := decide(s, command(testPlayerID, 5, 6)); err != nil {
		t.Errorf("sending again: %v", err)
	}
	if _, err := decideTurnBack(s, TurnBackCommand{WorldID: testWorldID, VillageID: testVillageID, MovementID: uuid.New()}); err != ErrPartyNotFound {
		t.Errorf("unknown party: %v", err)
	}
}

func TestAConquestUsesAnExpansionSlot(t *testing.T) {
	s := applyEvents(append(village(10, 3), &events.ConquestCompleted{WorldID: testWorldID, VillageID: testVillageID, MovementID: uuid.New(), ConqueredVillageID: uuid.New()})...)
	if _, err := decide(s, command(testPlayerID, 3, 4)); err != ErrNoExpansionSlot {
		t.Errorf("after a conquest with a level 10 Residence: %v", err)
	}
}

func TestAConqueredVillageObeysItsNewOwner(t *testing.T) {
	s := applyEvents(append(village(10, 3),
		&events.VillageConquered{WorldID: testWorldID, VillageID: testVillageID, PreviousOwnerID: testPlayerID, NewOwnerID: otherPlayerID, Tribe: support.Teutons},
		&events.TroopTrainingCompleted{WorldID: testWorldID, VillageID: testVillageID, QueueID: uuid.New(), TroopType: support.TeutonSettler, Amount: 3},
	)...)
	if _, err := decide(s, command(testPlayerID, 3, 4)); err != ErrNotVillageOwner {
		t.Errorf("old owner: %v", err)
	}
	evts, err := decide(s, command(otherPlayerID, 3, 4))
	if err != nil || evts[0].(*events.TroopsSent).Troops[support.TeutonSettler] != 3 {
		t.Errorf("new owner: %v %+v", err, evts)
	}
}
