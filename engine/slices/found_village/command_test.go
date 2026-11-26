package found_village

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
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

func village(residenceLevel, settlers int) []cqrs.Event {
	w := world.NewWorld(41)
	home, _ := w.GetCoordinate(0, 0)
	evts := []cqrs.Event{
		&events.VillageCreated{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, Tribe: support.Roman, Coordinate: home},
	}
	if residenceLevel > 0 {
		evts = append(evts, &events.BuildingCompleted{WorldID: testWorldID, VillageID: testVillageID, QueueID: uuid.New(), BuildingType: support.Residence, Slot: 25, NewLevel: residenceLevel})
	}
	if settlers > 0 {
		evts = append(evts, &events.TroopTrainingCompleted{WorldID: testWorldID, VillageID: testVillageID, QueueID: uuid.New(), TroopType: support.RomanSettler, Amount: settlers})
	}
	return evts
}

func command(player uuid.UUID, x, y int) Command {
	w := world.NewWorld(41)
	target, _ := w.GetCoordinate(x, y)
	return Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: player, NewVillageID: uuid.New(), Target: target, Distance: 5, CulturePoints: 500, Villages: 1, CurrentTick: 100}
}

func TestFoundVillage(t *testing.T) {
	tests := []struct {
		name   string
		events []cqrs.Event
		cmd    Command
		err    error
	}{
		{"happy path", village(10, 3), command(testPlayerID, 3, 4), nil},
		{"other player", village(10, 3), command(otherPlayerID, 3, 4), ErrNotVillageOwner},
		{"residence too low", village(9, 3), command(testPlayerID, 3, 4), ErrNoExpansionSlot},
		{"no residence", village(0, 3), command(testPlayerID, 3, 4), ErrNoExpansionSlot},
		{"two settlers", village(10, 2), command(testPlayerID, 3, 4), ErrNotEnoughSettlers},
		{"own tile", village(10, 3), command(testPlayerID, 0, 0), ErrSameLocation},
		{"too few culture points", village(10, 3), poor(command(testPlayerID, 3, 4)), ErrNotEnoughCulture},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			evts, err := decide(applyEvents(tt.events...), tt.cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err == nil {
				sent := evts[0].(*events.TroopsSent)
				// 5 fields at 5 fields per hour: an hour of travel.
				if sent.MovementType != support.MovementSettle || sent.Troops[support.RomanSettler] != 3 || sent.ArrivalTick != 100+3600 || sent.ToVillageID != tt.cmd.NewVillageID {
					t.Errorf("TroopsSent = %+v", sent)
				}
			}
		})
	}
}

func TestSecondPartyNeedsASecondSlot(t *testing.T) {
	evts := append(village(10, 6), &events.TroopsSent{WorldID: testWorldID, FromVillageID: testVillageID, MovementType: support.MovementSettle, Troops: support.Troops{support.RomanSettler: 3}})
	if _, err := decide(applyEvents(evts...), command(testPlayerID, 3, 4)); err != ErrNoExpansionSlot {
		t.Fatalf("second party from a level 10 Residence: %v", err)
	}
	evts = append(evts, &events.BuildingCompleted{WorldID: testWorldID, VillageID: testVillageID, QueueID: uuid.New(), BuildingType: support.Residence, Slot: 25, NewLevel: 20})
	if _, err := decide(applyEvents(evts...), command(testPlayerID, 3, 4)); err != nil {
		t.Fatalf("second party from a level 20 Residence: %v", err)
	}
}

func TestSettleIsIdempotent(t *testing.T) {
	cmd := SettleCommand{WorldID: testWorldID, VillageID: uuid.New(), PlayerID: testPlayerID, SourceVillageID: testVillageID, Name: "New", Tribe: support.Roman, Speed: 1, Layout: support.ResourceFieldLayout(3)}
	evts, err := settleDecide(settleInitial(), cmd)
	if err != nil || len(evts) != 2 {
		t.Fatalf("settle: %v, %d events", err, len(evts))
	}
	created := evts[0].(*events.VillageCreated)
	if created.IsCapital || created.VillageID != cmd.VillageID {
		t.Errorf("VillageCreated = %+v", created)
	}
	s := settleEvolve(settleInitial(), &cqrs.Envelope{Event: evts[0]})
	if again, _ := settleDecide(s, cmd); again != nil {
		t.Errorf("settled twice")
	}
}

func TestAnnounceIsIdempotent(t *testing.T) {
	cmd := AnnounceCommand{WorldID: testWorldID, VillageID: uuid.New(), PlayerID: testPlayerID, SourceVillageID: testVillageID, Name: "New"}
	evts, err := announceDecide(announceInitial(), cmd)
	if err != nil || len(evts) != 1 {
		t.Fatalf("announce: %v, %d events", err, len(evts))
	}
	founded := evts[0].(*events.VillageFounded)
	if founded.AggregateID() != testWorldID.String() || founded.SettlersUsed != 3 {
		t.Errorf("VillageFounded = %+v", founded)
	}
	s := announceEvolve(announceInitial(), &cqrs.Envelope{Event: founded})
	if again, _ := announceDecide(s, cmd); again != nil {
		t.Errorf("announced twice")
	}
}

func poor(c Command) Command {
	c.CulturePoints = 499 // a second village needs 500
	return c
}
