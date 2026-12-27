package starve_troops

import (
	"testing"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var wid, vid, party = uuid.New(), uuid.New(), uuid.New()

func apply(s state, evts ...cqrs.Event) state {
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

// hungry is a fresh village (750 crop) feeding 200 Legionnaires.
func hungry(extra ...cqrs.Event) state {
	return apply(initialState(), append([]cqrs.Event{
		&events.VillageCreated{WorldID: wid, VillageID: vid, PlayerID: uuid.New(), Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3), SpeedMultiplier: 1},
		&events.TroopTrainingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), TroopType: support.Legionnaire, Amount: 200},
	}, extra...)...)
}

func starveAt(t *testing.T, s state, tick int64) *events.TroopsStarved {
	t.Helper()
	evts, err := decide(s, Command{WorldID: wid, VillageID: vid, CurrentTick: tick})
	if err != nil {
		t.Fatal(err)
	}
	if len(evts) == 0 {
		return nil
	}
	return evts[0].(*events.TroopsStarved)
}

func TestTroopsStarveOnceTheGranaryIsEmpty(t *testing.T) {
	s := hungry()
	rate := s.village.Rate()[3]
	if rate >= 0 {
		t.Fatalf("crop rate %d", rate)
	}
	if e := starveAt(t, s, 3600); e != nil {
		t.Errorf("starved with crop in the granary: %+v", e)
	}
	// Four and a half hours on, the granary ran dry (750 crop at about
	// 190 an hour): Legionnaires (upkeep 1) die one per crop owed.
	v := s.village
	v.Settle(16200)
	e := starveAt(t, s, 16200)
	if e == nil || e.Own[support.Legionnaire] != v.Owed || v.Owed <= 0 || v.Owed >= 200 {
		t.Fatalf("starved %+v, owed %d", e, v.Owed)
	}
	s = apply(s, e)
	if s.village.Owed != 0 || s.village.Troops[support.Legionnaire] != 200-e.Own[support.Legionnaire] {
		t.Errorf("after: owed %d, troops %v", s.village.Owed, s.village.Troops)
	}
	if again := starveAt(t, s, 16200); again != nil {
		t.Errorf("starved twice in a tick: %+v", again)
	}
}

func TestReinforcementsStarveFirst(t *testing.T) {
	s := hungry(&events.ReinforcementArrived{WorldID: wid, MovementID: party, FromVillageID: uuid.New(), ToVillageID: vid, Troops: support.Troops{support.Phalanx: 3, support.Swordsman: 5}})
	e := starveAt(t, s, 36000)
	if e == nil {
		t.Fatal("nothing starved")
	}
	// The Gauls go first, the most numerous unit first: Swordsmen (upkeep
	// 1) until they are as few as the Phalanxes, then alternately.
	if dead := e.Reinforcements[party]; dead[support.Phalanx] != 3 || dead[support.Swordsman] != 5 {
		t.Errorf("reinforcements dead %v", dead)
	}
	if e.Own[support.Legionnaire] == 0 {
		t.Errorf("the rest owed is not paid by the own troops: %+v", e)
	}
	s = apply(s, e)
	if len(s.order) != 0 || s.village.Guests[support.Phalanx] != 0 {
		t.Errorf("the party is still there: %v %v", s.order, s.village.Guests)
	}
}

func TestCropComingInPaysWhatIsOwed(t *testing.T) {
	s := hungry()
	v := s.village
	v.Settle(36000)
	s = apply(s, &events.ResourcesReceived{WorldID: wid, VillageID: vid, Amount: support.Resources{0, 0, 0, v.Owed + 10}, Tick: 36000})
	if s.village.Owed != 0 || s.village.Balance[3] != 10 {
		t.Errorf("owed %d, crop %d", s.village.Owed, s.village.Balance[3])
	}
	if e := starveAt(t, s, 36000); e != nil {
		t.Errorf("starved after the crop came: %+v", e)
	}
}

func TestThePopulationAloneDoesNotStarve(t *testing.T) {
	s := hungry()
	v := s.village
	v.Settle(36000)
	all := starveAt(t, apply(s, &events.TroopsStarved{WorldID: wid, VillageID: vid, Own: support.Troops{support.Legionnaire: 200}, Tick: 36000}), 72000)
	if all != nil {
		t.Errorf("starved without troops: %+v", all)
	}
}

func TestPlusCropBonusCounts(t *testing.T) {
	// A village that just about feeds its troops with +25% crop.
	s := apply(initialState(),
		&events.VillageCreated{WorldID: wid, VillageID: vid, PlayerID: uuid.New(), Tribe: support.Roman, ResourceFieldLayout: support.ResourceFieldLayout(3), SpeedMultiplier: 1},
	)
	base := s.village.Rate()[3]
	s.village.Bonus = [4]int{0, 0, 0, 25}
	with := s.village.Rate()[3]
	s.village.Bonus = [4]int{}
	n := base + (with-base)/2 // eats more than it grows, less than with the bonus
	s = apply(s, &events.ResourcesConsumed{WorldID: wid, VillageID: vid, Amount: support.Resources{0, 0, 0, 750}})
	s = apply(s, &events.TroopTrainingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), TroopType: support.Legionnaire, Amount: int(n)})
	if e := starveAt(t, s, 360000); e == nil {
		t.Fatalf("no starvation without the bonus (base %d, with %d)", base, with)
	}
	evts, _ := decide(s, Command{WorldID: wid, VillageID: vid, CurrentTick: 360000, ProductionBonus: [4]int{0, 0, 0, 25}})
	if len(evts) != 0 {
		t.Errorf("starved with the bonus: %+v", evts[0])
	}
}
