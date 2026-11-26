package send_troops

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var wid, vid, target, player, other = uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()

func apply(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func village(rallyPoint int, troops support.Troops) []cqrs.Event {
	evts := []cqrs.Event{&events.VillageCreated{WorldID: wid, VillageID: vid, PlayerID: player, Tribe: support.Roman}}
	if rallyPoint > 0 {
		evts = append(evts, &events.BuildingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), BuildingType: support.RallyPoint, Slot: 39, NewLevel: rallyPoint})
	}
	for tt, n := range troops {
		evts = append(evts, &events.TroopTrainingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), TroopType: tt, Amount: int(n)})
	}
	return evts
}

func cmd(mt support.MovementType, troops support.Troops) Command {
	return Command{WorldID: wid, VillageID: vid, PlayerID: player, TargetVillageID: target, Target: world.NewCoordinate(3, 4), Troops: troops, MovementType: mt, Distance: 12, CurrentTick: 100}
}

func TestSendTroops(t *testing.T) {
	home := support.Troops{support.Legionnaire: 10, support.EquitesLegati: 2}
	tests := []struct {
		name   string
		events []cqrs.Event
		cmd    Command
		err    error
	}{
		{"attack", village(1, home), cmd(support.MovementAttack, support.Troops{support.Legionnaire: 5}), nil},
		{"reinforce own village", village(1, home), func() Command {
			c := cmd(support.MovementReinforce, support.Troops{support.Legionnaire: 5})
			c.TargetVillageID = vid
			return c
		}(), nil},
		{"attack own village", village(1, home), func() Command {
			c := cmd(support.MovementRaid, support.Troops{support.Legionnaire: 5})
			c.TargetVillageID = vid
			return c
		}(), ErrSameVillage},
		{"no rally point", village(0, home), cmd(support.MovementAttack, support.Troops{support.Legionnaire: 5}), ErrNoRallyPoint},
		{"too many", village(1, home), cmd(support.MovementAttack, support.Troops{support.Legionnaire: 11}), ErrNotEnoughTroops},
		{"other tribe's unit", village(1, home), cmd(support.MovementAttack, support.Troops{support.Clubswinger: 1}), ErrWrongTribe},
		{"nothing", village(1, home), cmd(support.MovementAttack, support.Troops{}), ErrNoTroops},
		{"settle is not a rally point movement", village(1, home), cmd(support.MovementSettle, support.Troops{support.Legionnaire: 1}), ErrInvalidMovement},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			evts, err := decide(apply(tt.events...), tt.cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err == nil {
				sent := evts[0].(*events.TroopsSent)
				// 12 fields at 6 per hour: two hours.
				if sent.ArrivalTick != 100+7200 || sent.Troops[support.Legionnaire] != 5 {
					t.Errorf("sent = %+v", sent)
				}
			}
		})
	}
}

func TestTroopsAreAwayUntilTheyReturn(t *testing.T) {
	s := apply(village(1, support.Troops{support.Legionnaire: 10})...)
	evts, _ := decide(s, cmd(support.MovementAttack, support.Troops{support.Legionnaire: 8}))
	sent := evts[0].(*events.TroopsSent)
	s = evolve(s, &cqrs.Envelope{Event: sent})
	if _, err := decide(s, cmd(support.MovementAttack, support.Troops{support.Legionnaire: 3})); err != ErrNotEnoughTroops {
		t.Fatalf("while away: %v", err)
	}
	ret, err := decideReturn(s, ReturnCommand{WorldID: wid, VillageID: vid, MovementID: sent.MovementID, Troops: support.Troops{support.Legionnaire: 6}, Resources: support.Resources{100, 0, 0, 0}})
	if err != nil || len(ret) != 2 {
		t.Fatalf("return: %v, %v", ret, err)
	}
	s = evolve(s, &cqrs.Envelope{Event: ret[0]})
	if s.troops[support.Legionnaire] != 8 {
		t.Errorf("at home after the return: %d, want 8 (two died)", s.troops[support.Legionnaire])
	}
	if again, _ := decideReturn(s, ReturnCommand{WorldID: wid, VillageID: vid, MovementID: sent.MovementID}); again != nil {
		t.Errorf("returned twice")
	}
}

func TestTournamentSquareSpeedsLongTrips(t *testing.T) {
	if TravelSeconds(10, 6, 5) != 6000 || TravelSeconds(30, 6, 5) != 12000 {
		t.Errorf("travel: %d, %d", TravelSeconds(10, 6, 5), TravelSeconds(30, 6, 5))
	}
}
