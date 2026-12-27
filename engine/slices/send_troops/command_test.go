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
	return tribeVillage(support.Roman, rallyPoint, troops)
}

func tribeVillage(tribe support.Tribe, rallyPoint int, troops support.Troops) []cqrs.Event {
	evts := []cqrs.Event{&events.VillageCreated{WorldID: wid, VillageID: vid, PlayerID: player, Tribe: tribe}}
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
		{"reinforce the village the troops are in", village(1, home), func() Command {
			c := cmd(support.MovementReinforce, support.Troops{support.Legionnaire: 5})
			c.TargetVillageID = vid
			return c
		}(), ErrSameVillage},
		{"reinforce another village", village(1, home), cmd(support.MovementReinforce, support.Troops{support.Legionnaire: 5}), nil},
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
		{"not the owner", village(1, home), func() Command {
			c := cmd(support.MovementAttack, support.Troops{support.Legionnaire: 5})
			c.PlayerID = other
			return c
		}(), ErrNotVillageOwner},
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

func TestScoutingMissions(t *testing.T) {
	home := support.Troops{support.Legionnaire: 10, support.EquitesLegati: 4}
	tests := []struct {
		name   string
		troops support.Troops
		option support.ScoutOption
		err    error
		want   support.ScoutOption
	}{
		{"scouts for resources", support.Troops{support.EquitesLegati: 3}, support.ScoutResources, nil, support.ScoutResources},
		{"scouts for defences", support.Troops{support.EquitesLegati: 3}, support.ScoutDefences, nil, support.ScoutDefences},
		{"the legacy default is resources", support.Troops{support.EquitesLegati: 3}, 0, nil, support.ScoutResources},
		{"only scouts", support.Troops{support.EquitesLegati: 3, support.Legionnaire: 1}, support.ScoutResources, ErrOnlyScouts, 0},
		{"unknown option", support.Troops{support.EquitesLegati: 3}, 7, ErrInvalidScoutOption, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := cmd(support.MovementSpy, tt.troops)
			c.ScoutOption = tt.option
			evts, err := decide(apply(village(1, home)...), c)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err == nil {
				sent := evts[0].(*events.TroopsSent)
				// 12 fields at 16 per hour: 45 minutes.
				if sent.MovementType != support.MovementSpy || sent.ScoutOption != tt.want || sent.ArrivalTick != 100+2700 {
					t.Errorf("sent = %+v", sent)
				}
			}
		})
	}
	c := cmd(support.MovementSpy, support.Troops{support.EquitesLegati: 1})
	c.TargetVillageID = vid
	if _, err := decide(apply(village(1, home)...), c); err != ErrSameVillage {
		t.Errorf("scouting the own village: %v", err)
	}
}

func TestCatapultTargetsAreGatedByTheRallyPoint(t *testing.T) {
	army := support.Troops{support.Legionnaire: 50, support.FireCatapult: 25}
	tests := []struct {
		name    string
		events  []cqrs.Event
		troops  support.Troops
		target  support.BuildingType
		target2 support.BuildingType
		twoRows bool
		err     error
	}{
		{"random at any level", village(1, army), army, 0, 0, false, nil},
		{"Warehouse needs level 3", village(2, army), army, support.Warehouse, 0, false, ErrCatapultTarget},
		{"Warehouse at level 3", village(3, army), army, support.Warehouse, 0, false, nil},
		{"Cropland needs level 5", village(3, army), army, support.Cropland, 0, false, ErrCatapultTarget},
		{"Cropland at level 5", village(5, army), army, support.Cropland, 0, false, nil},
		{"Main Building needs level 10", village(5, army), army, support.MainBuilding, 0, false, ErrCatapultTarget},
		{"Main Building at level 10", village(10, army), army, support.MainBuilding, 0, false, nil},
		{"never the Cranny", village(20, army), army, support.Cranny, 0, false, ErrCatapultTarget},
		{"a target needs catapults", village(10, army), support.Troops{support.Legionnaire: 50}, support.MainBuilding, 0, false, ErrNoCatapults},
		{"two rows need level 20", village(10, army), army, support.MainBuilding, support.Warehouse, true, ErrTwoCatapultTargets},
		{"two rows need 20 catapults", village(20, army), support.Troops{support.FireCatapult: 19}, support.MainBuilding, support.Warehouse, true, ErrTwoCatapultTargets},
		{"two rows", village(20, army), army, support.MainBuilding, support.Warehouse, true, nil},
		{"two rows, second random", village(20, army), army, support.MainBuilding, 0, true, nil},
		{"two rows, second gated too", village(20, army), army, support.MainBuilding, support.Trapper, true, ErrCatapultTarget},
		{"a Brewery leaves Teuton catapults aiming at random", append(tribeVillage(support.Teutons, 10, support.Troops{support.TeutonCatapult: 25}),
			&events.BuildingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), BuildingType: support.Brewery, Slot: 20, NewLevel: 1}),
			support.Troops{support.TeutonCatapult: 25}, support.MainBuilding, 0, false, ErrBreweryCatapults},
		{"a Brewery still allows random", append(tribeVillage(support.Teutons, 10, support.Troops{support.TeutonCatapult: 25}),
			&events.BuildingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), BuildingType: support.Brewery, Slot: 20, NewLevel: 1}),
			support.Troops{support.TeutonCatapult: 25}, 0, 0, false, nil},
		{"a Brewery allows two random rows", append(tribeVillage(support.Teutons, 20, support.Troops{support.TeutonCatapult: 25}),
			&events.BuildingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), BuildingType: support.Brewery, Slot: 20, NewLevel: 1}),
			support.Troops{support.TeutonCatapult: 25}, 0, 0, true, nil},
		{"a Brewery refuses an aimed second row", append(tribeVillage(support.Teutons, 20, support.Troops{support.TeutonCatapult: 25}),
			&events.BuildingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), BuildingType: support.Brewery, Slot: 20, NewLevel: 1}),
			support.Troops{support.TeutonCatapult: 25}, 0, support.Warehouse, true, ErrBreweryCatapults},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := cmd(support.MovementAttack, tt.troops)
			c.CatapultTarget, c.CatapultTarget2, c.TwoCatapultRows = tt.target, tt.target2, tt.twoRows
			evts, err := decide(apply(tt.events...), c)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err == nil {
				sent := evts[0].(*events.TroopsSent)
				if sent.CatapultTarget != tt.target || sent.CatapultTarget2 != tt.target2 || sent.TwoCatapultRows != tt.twoRows {
					t.Errorf("sent = %+v", sent)
				}
			}
		})
	}
	// A raid ignores the target: the siege engines idle (Automation.php).
	c := cmd(support.MovementRaid, army)
	c.CatapultTarget = support.Cranny
	evts, err := decide(apply(village(1, army)...), c)
	if err != nil || evts[0].(*events.TroopsSent).CatapultTarget != 0 {
		t.Errorf("raid: %v %+v", err, evts)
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

func TestAConqueringPartyStaysThere(t *testing.T) {
	s := apply(village(1, support.Troops{support.Legionnaire: 10, support.Senator: 2})...)
	evts, _ := decide(s, cmd(support.MovementAttack, support.Troops{support.Legionnaire: 8, support.Senator: 2}))
	sent := evts[0].(*events.TroopsSent)
	s = evolve(s, &cqrs.Envelope{Event: sent})
	record := RecordConquestCommand{WorldID: wid, VillageID: vid, MovementID: sent.MovementID, ConqueredVillageID: target, Stationed: support.Troops{support.Legionnaire: 8, support.Senator: 1}, CurrentTick: 900}
	out, err := decideRecordConquest(s, record)
	if err != nil || len(out) != 1 {
		t.Fatalf("record: %v, %v", out, err)
	}
	done := out[0].(*events.ConquestCompleted)
	if done.ConqueredVillageID != target || done.Stationed[support.Senator] != 1 || done.Tick != 900 {
		t.Errorf("ConquestCompleted = %+v", done)
	}
	s = evolve(s, &cqrs.Envelope{Event: done})
	if s.troops[support.Senator] != 0 || s.troops[support.Legionnaire] != 2 {
		t.Errorf("troops at home: %v", s.troops)
	}
	if again, _ := decideRecordConquest(s, record); again != nil {
		t.Errorf("recorded twice")
	}
	if again, _ := decideReturn(s, ReturnCommand{WorldID: wid, VillageID: vid, MovementID: sent.MovementID}); again != nil {
		t.Errorf("a conquering party came home")
	}
	if _, err := decideRecordConquest(s, RecordConquestCommand{WorldID: wid, VillageID: vid, MovementID: uuid.New()}); err != ErrMovementNotFound {
		t.Errorf("unknown movement: %v", err)
	}
}

func TestAConqueredVillageObeysItsNewOwner(t *testing.T) {
	s := apply(append(village(1, support.Troops{support.Legionnaire: 10}),
		&events.VillageConquered{WorldID: wid, VillageID: vid, PreviousOwnerID: player, NewOwnerID: other, Tribe: support.Teutons},
		&events.TroopTrainingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), TroopType: support.Clubswinger, Amount: 3},
	)...)
	if _, err := decide(s, cmd(support.MovementAttack, support.Troops{support.Legionnaire: 1})); err != ErrNotVillageOwner {
		t.Errorf("old owner: %v", err)
	}
	c := cmd(support.MovementAttack, support.Troops{support.Clubswinger: 3})
	c.PlayerID = other
	if _, err := decide(s, c); err != nil {
		t.Errorf("new owner: %v", err)
	}
	if s.troops[support.Legionnaire] != 0 {
		t.Errorf("the old troops survived the conquest: %v", s.troops)
	}
}

func TestTournamentSquareSpeedsLongTrips(t *testing.T) {
	if TravelSeconds(10, 6, 5) != 6000 || TravelSeconds(30, 6, 5) != 12000 {
		t.Errorf("travel: %d, %d", TravelSeconds(10, 6, 5), TravelSeconds(30, 6, 5))
	}
}

// A party can be called back within 90 seconds of leaving, by its owner,
// once: it walks home as long as it walked out.
func TestCallingTroopsBack(t *testing.T) {
	s := apply(village(1, support.Troops{support.Legionnaire: 10})...)
	evts, _ := decide(s, cmd(support.MovementRaid, support.Troops{support.Legionnaire: 8}))
	sent := evts[0].(*events.TroopsSent)
	s = evolve(s, &cqrs.Envelope{Event: sent})
	call := CancelCommand{WorldID: wid, VillageID: vid, MovementID: sent.MovementID, PlayerID: player, CurrentTick: sent.DepartureTick + 30}

	if _, err := decideCancel(s, CancelCommand{WorldID: wid, VillageID: vid, MovementID: sent.MovementID, PlayerID: other, CurrentTick: call.CurrentTick}); err != ErrNotYourTroops {
		t.Errorf("a stranger: %v", err)
	}
	late := call
	late.CurrentTick = sent.DepartureTick + support.CallBackSeconds
	if _, err := decideCancel(s, late); err != ErrCancelTooLate {
		t.Errorf("after 90 seconds: %v", err)
	}
	out, err := decideCancel(s, call)
	if err != nil {
		t.Fatal(err)
	}
	back := out[0].(*events.TroopsTurnedBack)
	if back.ReturnTick != sent.DepartureTick+60 || back.ToVillageID != target || back.Troops[support.Legionnaire] != 8 {
		t.Errorf("turned back %+v", back)
	}
	s = evolve(s, &cqrs.Envelope{Event: back})
	if _, err := decideCancel(s, call); err != ErrMovementNotFound {
		t.Errorf("twice: %v", err)
	}
	// It still comes home through the return.
	if ret, err := decideReturn(s, ReturnCommand{WorldID: wid, VillageID: vid, MovementID: sent.MovementID, Troops: back.Troops}); err != nil || len(ret) != 1 {
		t.Errorf("return: %v %v", ret, err)
	}
}

// A party about to arrive cannot be called back, even within 90 seconds.
func TestCallingBackStopsAtArrival(t *testing.T) {
	if support.CanCallBack(100, 120, 120) || !support.CanCallBack(100, 120, 119) || support.CanCallBack(100, 1000, 190) {
		t.Errorf("CanCallBack")
	}
}
