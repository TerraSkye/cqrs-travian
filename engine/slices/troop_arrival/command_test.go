package troop_arrival

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var wid, vid, attacker, defender, attackerVillage = uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()

func apply(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func village(troops support.Troops, extra ...cqrs.Event) state {
	evts := []cqrs.Event{&events.VillageCreated{WorldID: wid, VillageID: vid, PlayerID: defender, Tribe: support.Gual, ResourceFieldLayout: support.ResourceFieldLayout(3)}}
	for tt, n := range troops {
		evts = append(evts, &events.TroopTrainingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), TroopType: tt, Amount: int(n)})
	}
	return apply(append(evts, extra...)...)
}

func built(t support.BuildingType, slot, level int) cqrs.Event {
	return &events.BuildingCompleted{WorldID: wid, VillageID: vid, QueueID: uuid.New(), BuildingType: t, Slot: slot, NewLevel: level}
}

func attack(troops support.Troops, raid bool) ResolveBattleCommand {
	return ResolveBattleCommand{WorldID: wid, VillageID: vid, MovementID: uuid.New(), AttackerVillage: attackerVillage, AttackerPlayer: attacker, AttackerTribe: support.Roman, Attacker: support.Army{Troops: troops}, AttackerPop: 50, Raid: raid, CurrentTick: 500}
}

func eventsOf[T cqrs.Event](evts []cqrs.Event) []T {
	var out []T
	for _, e := range evts {
		if ev, ok := e.(T); ok {
			out = append(out, ev)
		}
	}
	return out
}

func TestRaidOnAnEmptyVillageLoots(t *testing.T) {
	s := village(nil, &events.ResourcesReceived{WorldID: wid, VillageID: vid, Amount: support.Resources{250, 250, 250, 250}}) // 1000 each
	evts, err := decideBattle(s, attack(support.Troops{support.Legionnaire: 10}, true))
	if err != nil {
		t.Fatal(err)
	}
	battle := evts[0].(*events.BattleResolved)
	if !battle.AttackerWon || battle.AttackerTroopsAfter[support.Legionnaire] != 10 || !battle.Raid {
		t.Fatalf("battle = %+v", battle)
	}
	// 10 Legionnaires carry 500: 125 of each resource.
	if battle.ResourcesLooted != (support.Resources{125, 125, 125, 125}) {
		t.Errorf("loot = %v", battle.ResourcesLooted)
	}
	raided := evts[1].(*events.ResourcesRaided)
	if raided.Amount != battle.ResourcesLooted {
		t.Errorf("ResourcesRaided = %+v", raided)
	}
	s = evolve(s, &cqrs.Envelope{Event: battle})
	if again, _ := decideBattle(s, ResolveBattleCommand{WorldID: wid, VillageID: vid, MovementID: battle.MovementID}); again != nil {
		t.Errorf("fought twice")
	}
}

func TestDefendersAndReinforcementsTakeLosses(t *testing.T) {
	movement := uuid.New()
	s := village(support.Troops{support.Phalanx: 100}, &events.ReinforcementArrived{WorldID: wid, MovementID: movement, FromVillageID: uuid.New(), ToVillageID: vid, Troops: support.Troops{support.Praetorian: 100}})
	evts, err := decideBattle(s, attack(support.Troops{support.Imperian: 100}, false))
	if err != nil {
		t.Fatal(err)
	}
	battle := evts[0].(*events.BattleResolved)
	// 7000 attack against 4000 + 6500 defence: the defender wins; the
	// attacker dies, the defenders lose a share.
	if battle.AttackerWon || len(battle.AttackerTroopsAfter) != 0 || battle.DefenderTroopsBefore[support.Phalanx] != 100 || battle.DefenderTroopsAfter[support.Phalanx] >= 100 {
		t.Fatalf("battle = %+v", battle)
	}
	if lost := battle.ReinforcementLosses[movement][support.Praetorian]; lost <= 0 || lost >= 100 {
		t.Errorf("reinforcement losses = %v", battle.ReinforcementLosses)
	}
	killed := evts[1].(*events.TroopsKilled)
	if killed.Troops[support.Phalanx] != 100-battle.DefenderTroopsAfter[support.Phalanx] {
		t.Errorf("TroopsKilled = %+v", killed)
	}
	s = evolve(s, &cqrs.Envelope{Event: battle})
	if s.reinforcements[movement].troops[support.Praetorian] != 100-battle.ReinforcementLosses[movement][support.Praetorian] {
		t.Errorf("stationed after the battle: %v", s.reinforcements[movement].troops)
	}
}

func TestRamsAndCatapultsDamage(t *testing.T) {
	s := village(nil, built(support.Palisade, 40, 3), built(support.Warehouse, 20, 5))
	cmd := attack(support.Troops{support.Legionnaire: 300, support.RomanRam: 40, support.FireCatapult: 40}, false)
	cmd.CatapultTarget = support.Warehouse
	evts, err := decideBattle(s, cmd)
	if err != nil {
		t.Fatal(err)
	}
	walls, destroyed := eventsOf[*events.WallDamaged](evts), eventsOf[*events.BuildingDestroyed](evts)
	if len(walls) != 1 || walls[0].NewLevel >= 3 || len(destroyed) != 1 || destroyed[0].ToLevel >= 5 || destroyed[0].Slot != 20 {
		t.Errorf("wall %+v, destroyed %+v", walls, destroyed)
	}
	battle := evts[0].(*events.BattleResolved)
	if len(battle.CatapultTargets) != 1 || battle.CatapultTargets[0] != 20 || battle.BuildingDamage[20] != 5-destroyed[0].ToLevel {
		t.Errorf("battle = %+v", battle)
	}
}

func TestCatapultTargets(t *testing.T) {
	buildings := []cqrs.Event{built(support.Warehouse, 20, 5), built(support.Granary, 21, 5), built(support.Cranny, 22, 1), built(support.Palisade, 40, 2)}
	tests := []struct {
		name    string
		target  support.BuildingType
		target2 support.BuildingType
		twoRows bool
		rolls   []int
		raid    bool
		want    []int // slots hit
	}{
		{"the roll picks a random target", 0, 0, false, []int{1}, false, []int{21}},
		{"never the wall", 0, 0, false, []int{3}, false, []int{20}},
		{"a missing target picks another at random", support.MainBuilding, 0, false, []int{2}, false, []int{22}},
		{"two rows", support.Warehouse, support.Granary, true, []int{0, 0}, false, []int{20, 21}},
		// The first row razes the Warehouse; the second finds it gone and
		// picks another building.
		{"two rows on one building", support.Warehouse, support.Warehouse, true, []int{0, 0}, false, []int{20, 21}},
		{"no rolls still land", support.Granary, 0, false, nil, false, []int{21}},
		{"raids leave the catapults idle", support.Granary, 0, false, []int{0}, true, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := village(nil, buildings...)
			cmd := attack(support.Troops{support.Legionnaire: 300, support.FireCatapult: 40}, tt.raid)
			cmd.CatapultTarget, cmd.CatapultTarget2, cmd.TwoCatapultRows, cmd.CatapultRolls = tt.target, tt.target2, tt.twoRows, tt.rolls
			evts, err := decideBattle(s, cmd)
			if err != nil {
				t.Fatal(err)
			}
			battle := evts[0].(*events.BattleResolved)
			if len(battle.CatapultTargets) != len(tt.want) {
				t.Fatalf("targets = %v, want %v (%+v)", battle.CatapultTargets, tt.want, battle)
			}
			for i, slot := range tt.want {
				if battle.CatapultTargets[i] != slot {
					t.Errorf("targets = %v, want %v", battle.CatapultTargets, tt.want)
				}
				if battle.BuildingDamage[slot] <= 0 {
					t.Errorf("slot %d undamaged: %v", slot, battle.BuildingDamage)
				}
			}
			if tt.raid && len(eventsOf[*events.BuildingDestroyed](evts)) != 0 {
				t.Errorf("a raid destroyed a building")
			}
		})
	}
}

func chiefAttack(chiefs int64) ResolveBattleCommand {
	cmd := attack(support.Troops{support.Legionnaire: 300, support.Senator: chiefs}, false)
	cmd.AttackerPop, cmd.DefenderPop = 500, 500 // morale 1
	cmd.AttackerCulturePoints = 100000
	cmd.AttackerVillages = 1
	cmd.AttackerFreeExpansionSlots = 1
	cmd.DefenderVillages = 2
	cmd.LoyaltyRolls = []int{30, 30, 30, 30}
	return cmd
}

func TestChiefsNeedTheRightConditions(t *testing.T) {
	tests := []struct {
		name   string
		extra  []cqrs.Event
		tweak  func(*ResolveBattleCommand)
		want   support.ChiefOutcome
		events int // loyalty events
	}{
		{"raid", nil, func(c *ResolveBattleCommand) { c.Raid = true }, support.ChiefRaid, 0},
		{"not enough culture points", nil, func(c *ResolveBattleCommand) { c.AttackerCulturePoints = 0 }, support.ChiefNoCulturePoints, 0},
		{"the last village", nil, func(c *ResolveBattleCommand) { c.DefenderVillages = 1 }, support.ChiefCannotTakeOver, 0},
		{"no expansion slot", nil, func(c *ResolveBattleCommand) { c.AttackerFreeExpansionSlots = 0 }, support.ChiefCannotTakeOver, 0},
		{"a capital", []cqrs.Event{&events.VillageCreated{WorldID: wid, VillageID: vid, PlayerID: defender, Tribe: support.Gual, IsCapital: true}}, nil, support.ChiefCannotTakeOver, 0},
		{"the Residence stands", []cqrs.Event{built(support.Residence, 25, 10)}, nil, support.ChiefResidenceStanding, 0},
		{"the Palace stands", []cqrs.Event{built(support.Palace, 25, 1)}, nil, support.ChiefResidenceStanding, 0},
		{"lowered", nil, func(c *ResolveBattleCommand) { c.Attacker.Troops[support.Senator] = 1 }, support.ChiefLoyaltyLowered, 1},
		{"conquered", nil, nil, support.ChiefConquered, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := village(nil, tt.extra...)
			cmd := chiefAttack(4)
			if tt.tweak != nil {
				tt.tweak(&cmd)
			}
			evts, err := decideBattle(s, cmd)
			if err != nil {
				t.Fatal(err)
			}
			battle := evts[0].(*events.BattleResolved)
			if battle.ChiefOutcome != tt.want {
				t.Errorf("outcome = %q, want %q (%+v)", battle.ChiefOutcome, tt.want, battle)
			}
			if n := len(eventsOf[*events.LoyaltyChanged](evts)); n != tt.events {
				t.Errorf("%d LoyaltyChanged, want %d", n, tt.events)
			}
		})
	}
}

func TestChiefsLowerTheLoyaltyWithTheirRolls(t *testing.T) {
	s := village(nil)
	cmd := chiefAttack(2)
	cmd.LoyaltyRolls = []int{25, 20, 30} // one per chief sent; only the survivors count
	evts, err := decideBattle(s, cmd)
	if err != nil {
		t.Fatal(err)
	}
	battle := evts[0].(*events.BattleResolved)
	loyalty := eventsOf[*events.LoyaltyChanged](evts)[0]
	if battle.LoyaltyBefore != 100 || battle.LoyaltyAfter != 55 || battle.LoyaltyChange != 45 || len(battle.LoyaltyRolls) != 2 {
		t.Errorf("battle = %+v", battle)
	}
	if loyalty.OldLoyalty != 100 || loyalty.NewLoyalty != 55 || loyalty.Reduction != 45 || loyalty.Tick != 500 || loyalty.AttackerID != attacker {
		t.Errorf("LoyaltyChanged = %+v", loyalty)
	}
	// Celebrations and the Brewery change the rolls' worth.
	cmd.AttackerCelebrating = true
	evts, _ = decideBattle(s, cmd)
	if b := evts[0].(*events.BattleResolved); b.LoyaltyAfter != 45 {
		t.Errorf("with a great celebration at home: %d, want 45", b.LoyaltyAfter)
	}
	cmd.AttackerCelebrating = false
	s = village(nil, &events.CelebrationStarted{WorldID: wid, VillageID: vid, Type: support.GreatCelebration, EndTick: 1000})
	evts, _ = decideBattle(s, cmd)
	if b := evts[0].(*events.BattleResolved); b.LoyaltyAfter != 65 {
		t.Errorf("with a great celebration at the target: %d, want 65", b.LoyaltyAfter)
	}
	cmd.AttackerTribe, cmd.BreweryLevel = support.Teutons, 1
	cmd.Attacker.Troops = support.Troops{support.Clubswinger: 300, support.Chief: 2}
	evts, _ = decideBattle(village(nil), cmd)
	if b := evts[0].(*events.BattleResolved); b.LoyaltyAfter != 77 { // 45 / 2 = 22.5: 77.5, floored
		t.Errorf("Teutons with a Brewery: %d, want 77", b.LoyaltyAfter)
	}
}

func TestLoyaltyRegeneratesFromTheResidence(t *testing.T) {
	// Loyalty 50 at tick 0, a level 1 Residence: +1 per hour, 60 after ten
	// hours; this attack's catapults raze the Residence, then one chief
	// takes 20 off.
	s := village(nil, built(support.Residence, 25, 1), &events.LoyaltyChanged{WorldID: wid, VillageID: vid, OldLoyalty: 80, NewLoyalty: 50, Tick: 0})
	cmd := chiefAttack(1)
	cmd.Attacker.Troops[support.FireCatapult] = 20
	cmd.CatapultTarget = support.Residence
	cmd.LoyaltyRolls = []int{20}
	cmd.CurrentTick = 10 * 3600
	evts, err := decideBattle(s, cmd)
	if err != nil {
		t.Fatal(err)
	}
	battle := evts[0].(*events.BattleResolved)
	if battle.ChiefOutcome != support.ChiefLoyaltyLowered || battle.LoyaltyBefore != 60 || battle.LoyaltyAfter != 40 {
		t.Errorf("battle = %+v", battle)
	}
	// Without a Residence nothing regenerates.
	s = village(nil, &events.LoyaltyChanged{WorldID: wid, VillageID: vid, OldLoyalty: 80, NewLoyalty: 50, Tick: 0})
	cmd.Attacker.Troops = support.Troops{support.Legionnaire: 300, support.Senator: 1}
	evts, _ = decideBattle(s, cmd)
	if b := evts[0].(*events.BattleResolved); b.LoyaltyBefore != 50 {
		t.Errorf("without a Residence: %d, want 50", b.LoyaltyBefore)
	}
}

func TestConquest(t *testing.T) {
	buildings := []cqrs.Event{built(support.MainBuilding, 26, 5), built(support.Trapper, 20, 2), built(support.Cranny, 21, 2), built(support.Palisade, 40, 3), built(support.Woodcutter, 1, 1)}
	tests := []struct {
		name        string
		attackerPop int
		wantLevels  map[int]int // after the conquest
	}{
		{"a weaker attacker only loses the wall", 500, map[int]int{26: 5, 20: 2, 21: 2, 40: 0, 1: 1}},
		{"a stronger attacker takes a level off everything", 501, map[int]int{26: 4, 20: 0, 21: 1, 40: 0, 1: 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := village(support.Troops{support.Phalanx: 2}, buildings...)
			cmd := chiefAttack(4)
			cmd.AttackerPop = tt.attackerPop
			evts, err := decideBattle(s, cmd)
			if err != nil {
				t.Fatal(err)
			}
			battle := evts[0].(*events.BattleResolved)
			if battle.ChiefOutcome != support.ChiefConquered || !battle.Conquered || battle.LoyaltyAfter != 0 {
				t.Fatalf("battle = %+v", battle)
			}
			conquered := eventsOf[*events.VillageConquered](evts)
			if len(conquered) != 1 || conquered[0].NewOwnerID != attacker || conquered[0].PreviousOwnerID != defender || conquered[0].Tribe != support.Roman || conquered[0].Tick != 500 || conquered[0].AttackerVillage != attackerVillage {
				t.Errorf("VillageConquered = %+v", conquered)
			}
			if raided := eventsOf[*events.ResourcesRaided](evts); len(raided) != 0 || battle.ResourcesLooted != (support.Resources{}) {
				t.Errorf("a conquest loots nothing: %+v %v", raided, battle.ResourcesLooted)
			}
			stationed := eventsOf[*events.ReinforcementArrived](evts)
			if len(stationed) != 1 || stationed[0].Troops[support.Senator] != 3 || stationed[0].Troops[support.Legionnaire] != 300 || stationed[0].FromVillageID != attackerVillage || stationed[0].FromPlayerID != attacker {
				t.Errorf("stationed = %+v", stationed)
			}
			for _, e := range evts {
				s = evolve(s, &cqrs.Envelope{Event: e})
			}
			for slot, level := range tt.wantLevels {
				if s.slotLevels[slot] != level {
					t.Errorf("slot %d at %d, want %d", slot, s.slotLevels[slot], level)
				}
			}
			if s.playerID != attacker || s.tribe != support.Roman || s.loyalty != 0 || len(s.troops) != 0 || len(s.reinforcements) != 1 {
				t.Errorf("after the conquest: owner %v tribe %s loyalty %v troops %v reinforcements %d", s.playerID, s.tribe, s.loyalty, s.troops, len(s.reinforcements))
			}
		})
	}
}

func TestScouting(t *testing.T) {
	// 1000 of everything: a level 20 Warehouse and Granary hold it; the
	// stock reported is settled to the arrival tick (the troops eat crop).
	stock := []cqrs.Event{built(support.Warehouse, 20, 20), built(support.Granary, 21, 20), &events.ResourcesReceived{WorldID: wid, VillageID: vid, Amount: support.Resources{250, 250, 250, 250}}}
	scout := func(option support.ScoutOption) ScoutCommand {
		return ScoutCommand{WorldID: wid, VillageID: vid, MovementID: uuid.New(), AttackerVillage: attackerVillage, AttackerPlayer: attacker, AttackerTribe: support.Roman, Attacker: support.Army{Troops: support.Troops{support.EquitesLegati: 5}}, AttackerPop: 50, DefenderPop: 50, Option: option, CurrentTick: 500}
	}
	t.Run("undetected scouts see the resources", func(t *testing.T) {
		s := village(support.Troops{support.Phalanx: 50}, stock...)
		evts, err := decideScout(s, scout(support.ScoutResources))
		if err != nil {
			t.Fatal(err)
		}
		m := evts[0].(*events.SpyMissionCompleted)
		if want := s.village.Stock(500); m.Detected || m.SpiesLost != 0 || !m.Success || m.ResourcesFound != want || want[0] < 1000 || want[3] >= 1000 || m.TroopsFound[support.Phalanx] != 50 || m.DefensesFound || m.DefenderPlayer != defender || m.ResolvedTick != 500 {
			t.Errorf("mission = %+v", m)
		}
		s = evolve(s, &cqrs.Envelope{Event: m})
		if again, _ := decideScout(s, ScoutCommand{WorldID: wid, VillageID: vid, MovementID: m.MovementID}); again != nil {
			t.Errorf("scouted twice")
		}
	})
	t.Run("defences", func(t *testing.T) {
		s := village(nil, append(stock, built(support.Palisade, 40, 4), built(support.Residence, 25, 7), built(support.Cranny, 22, 1))...)
		evts, _ := decideScout(s, scout(support.ScoutDefences))
		m := evts[0].(*events.SpyMissionCompleted)
		if !m.DefensesFound || m.WallLevel != 4 || m.ResidenceLevel != 7 || m.PalaceLevel != 0 || m.CrannyCapacity != support.CrannyCapacity(support.Gual, []int{1}) || m.ResourcesFound != (support.Resources{}) {
			t.Errorf("mission = %+v", m)
		}
	})
	t.Run("the defender's scouts fight back", func(t *testing.T) {
		movement := uuid.New()
		s := village(support.Troops{support.Pathfinder: 2}, append(stock, &events.ReinforcementArrived{WorldID: wid, MovementID: movement, FromVillageID: uuid.New(), ToVillageID: vid, Troops: support.Troops{support.Scout: 3}})...)
		evts, _ := decideScout(s, scout(support.ScoutResources))
		m := evts[0].(*events.SpyMissionCompleted)
		// 5 × 35 against 5 × 20: (100/175)^1.5 = 43% of the party dies.
		if !m.Detected || m.DefenderSpies != 5 || m.SpiesLost != 2 || m.ScoutsLost[support.EquitesLegati] != 2 || !m.Success || m.ResourcesFound[0] < 1000 {
			t.Errorf("mission = %+v", m)
		}
		if len(evts) != 1 {
			t.Errorf("the defender lost something: %+v", evts)
		}
	})
	t.Run("a wiped-out party reports nothing", func(t *testing.T) {
		s := village(support.Troops{support.Pathfinder: 100}, stock...)
		evts, _ := decideScout(s, scout(support.ScoutResources))
		m := evts[0].(*events.SpyMissionCompleted)
		if m.Success || m.SpiesLost != 5 || m.ResourcesFound != (support.Resources{}) || len(m.TroopsFound) != 0 {
			t.Errorf("mission = %+v", m)
		}
	})
}

func TestReinforceIsIdempotent(t *testing.T) {
	s := village(nil)
	cmd := ReinforceCommand{WorldID: wid, VillageID: vid, MovementID: uuid.New(), FromVillageID: attackerVillage, FromPlayerID: attacker, Troops: support.Troops{support.Legionnaire: 5}}
	evts, err := decideReinforce(s, cmd)
	if err != nil || len(evts) != 1 {
		t.Fatalf("reinforce: %v, %v", evts, err)
	}
	s = evolve(s, &cqrs.Envelope{Event: evts[0]})
	if again, _ := decideReinforce(s, cmd); again != nil {
		t.Errorf("stationed twice")
	}
}

// The loot comes from the stock settled to the arrival tick, and the
// battle's events carry that tick.
func TestLootComesFromTheSettledStock(t *testing.T) {
	s := village(support.Troops{support.Phalanx: 1})
	evts, err := decideBattle(s, attack(support.Troops{support.Legionnaire: 1000}, true))
	if err != nil {
		t.Fatal(err)
	}
	raided := eventsOf[*events.ResourcesRaided](evts)
	if want := s.village.Stock(500); len(raided) != 1 || raided[0].Amount != want || raided[0].Tick != 500 || want[0] <= 750 {
		t.Errorf("raided = %+v, want %v at tick 500", raided, want)
	}
	if killed := eventsOf[*events.TroopsKilled](evts); len(killed) != 1 || killed[0].Tick != 500 {
		t.Errorf("killed = %+v", killed)
	}
	reinforced, _ := decideReinforce(s, ReinforceCommand{WorldID: wid, VillageID: vid, MovementID: uuid.New(), FromVillageID: attackerVillage, FromPlayerID: attacker, Troops: support.Troops{support.Legionnaire: 5}, CurrentTick: 600})
	if arrived := reinforced[0].(*events.ReinforcementArrived); arrived.Tick != 600 {
		t.Errorf("ReinforcementArrived.Tick = %d, want 600", arrived.Tick)
	}
}
