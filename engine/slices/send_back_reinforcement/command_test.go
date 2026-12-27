package send_back_reinforcement

import (
	"errors"
	"testing"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var wid, host, hostOwner, home, sender, movement = uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()

func stationed(extra ...cqrs.Event) state {
	s := initialState()
	for _, e := range append([]cqrs.Event{
		&events.VillageCreated{WorldID: wid, VillageID: host, PlayerID: hostOwner, Tribe: support.Gual, SpeedMultiplier: 1},
		&events.ReinforcementArrived{WorldID: wid, MovementID: movement, FromVillageID: home, FromPlayerID: sender, ToVillageID: host, Troops: support.Troops{support.Legionnaire: 10, support.EquitesImperatoris: 4}},
	}, extra...) {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func back(by uuid.UUID, troops support.Troops) Command {
	return Command{WorldID: wid, VillageID: host, MovementID: movement, PlayerID: by, Troops: troops, Distance: 6, CurrentTick: 100}
}

func TestSendBackPartOfTheParty(t *testing.T) {
	s := stationed()
	evts, err := decide(s, back(hostOwner, support.Troops{support.Legionnaire: 4}))
	if err != nil {
		t.Fatal(err)
	}
	e := evts[0].(*events.ReinforcementRecalled)
	// Legionnaires walk 6 fields/h: 6 fields take an hour at speed 1.
	if e.FromVillageID != home || e.ToVillageID != host || e.Troops[support.Legionnaire] != 4 || e.ReturnTick != 100+3600 || e.Tick != 100 || e.ReturnMovementID == uuid.Nil {
		t.Fatalf("event = %+v", e)
	}
	s = evolve(s, &cqrs.Envelope{Event: e})
	if _, err := decide(s, back(sender, support.Troops{support.Legionnaire: 7})); !errors.Is(err, ErrTooMany) {
		t.Errorf("7 of the 6 left: %v", err)
	}
	// The sender sends the rest; the party is gone afterwards.
	evts, err = decide(s, back(sender, support.Troops{support.Legionnaire: 6, support.EquitesImperatoris: 4}))
	if err != nil {
		t.Fatal(err)
	}
	s = evolve(s, &cqrs.Envelope{Event: evts[0]})
	if _, err := decide(s, back(sender, support.Troops{support.Legionnaire: 1})); !errors.Is(err, ErrPartyNotFound) {
		t.Errorf("after all went home: %v", err)
	}
}

func TestSendBackRules(t *testing.T) {
	cases := []struct {
		name string
		s    state
		cmd  Command
		want error
	}{
		{"a stranger", stationed(), back(uuid.New(), support.Troops{support.Legionnaire: 1}), ErrNotYours},
		{"negative", stationed(), back(sender, support.Troops{support.Legionnaire: -1}), ErrNegative},
		{"nothing", stationed(), back(sender, support.Troops{support.Legionnaire: 0}), ErrNoTroops},
		{"a unit the party lacks", stationed(), back(sender, support.Troops{support.Praetorian: 1}), ErrTooMany},
		{"unknown party", stationed(), Command{WorldID: wid, VillageID: host, MovementID: uuid.New(), PlayerID: sender, Troops: support.Troops{support.Legionnaire: 1}, Distance: 1}, ErrPartyNotFound},
		{"no village", initialState(), back(sender, support.Troops{support.Legionnaire: 1}), ErrVillageNotFound},
		{"losses count", stationed(&events.BattleResolved{WorldID: wid, MovementID: uuid.New(), DefenderVillage: host, ReinforcementLosses: map[uuid.UUID]support.Troops{movement: {support.Legionnaire: 8}}}), back(sender, support.Troops{support.Legionnaire: 3}), ErrTooMany},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := decide(c.s, c.cmd); !errors.Is(err, c.want) {
				t.Errorf("err = %v, want %v", err, c.want)
			}
		})
	}
}

func TestTheSlowestUnitAndTournamentSquareSetThePace(t *testing.T) {
	cmd := back(sender, support.Troops{support.Legionnaire: 1, support.EquitesImperatoris: 1})
	cmd.Distance = 60
	evts, err := decide(stationed(), cmd)
	if err != nil {
		t.Fatal(err)
	}
	slow := evts[0].(*events.ReinforcementRecalled).ReturnTick
	cmd.HomeTournamentSquare = 10
	evts, _ = decide(stationed(), cmd)
	if fast := evts[0].(*events.ReinforcementRecalled).ReturnTick; fast >= slow || slow != 100+36000 {
		t.Errorf("slow %d, with a Tournament Square %d", slow, fast)
	}
}
