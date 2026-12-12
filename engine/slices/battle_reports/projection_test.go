package battle_reports

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func setup(t *testing.T) (*cqrs.EventGroupProcessor, func(...cqrs.Event)) {
	t.Helper()
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	return handler, func(evts ...cqrs.Event) {
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestBothPlayersGetTheReport(t *testing.T) {
	_, apply := setup(t)
	world, a, b, pa, pb := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	apply(
		&events.VillageCreated{WorldID: world, VillageID: a, PlayerID: pa, Name: "Rome"},
		&events.VillageCreated{WorldID: world, VillageID: b, PlayerID: pb, Name: "Gaulia"},
		&events.BattleResolved{WorldID: world, BattleID: uuid.New(), MovementID: uuid.New(), AttackerVillage: a, AttackerPlayer: pa, DefenderVillage: b, AttackerTroopsBefore: support.Troops{support.Legionnaire: 10}, AttackerTroopsAfter: support.Troops{support.Legionnaire: 7}, DefenderTroopsBefore: support.Troops{support.Phalanx: 5}, DefenderTroopsAfter: support.Troops{}, AttackerWon: true, ResourcesLooted: support.Resources{100, 50, 0, 0}, Raid: true, ResolvedTick: 900},
	)
	mine, _ := HandleQuery(t.Context(), Query{PlayerID: pa})
	theirs, _ := HandleQuery(t.Context(), Query{PlayerID: pb})
	if len(mine.Data) != 1 || len(theirs.Data) != 1 || !mine.Data[0].AttackerSide || theirs.Data[0].AttackerSide {
		t.Fatalf("mine %+v theirs %+v", mine.Data, theirs.Data)
	}
	r := mine.Data[0]
	if r.Title() != "Rome raids Gaulia" || r.Attacker.Losses[support.Legionnaire] != 3 || r.Defender.Losses[support.Phalanx] != 5 || r.Loot[0] != 100 {
		t.Errorf("report = %+v", r)
	}
}

func TestChiefReportsAndConquest(t *testing.T) {
	_, apply := setup(t)
	world, a, b, pa, pb := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	apply(
		&events.VillageCreated{WorldID: world, VillageID: a, PlayerID: pa, Name: "Rome"},
		&events.VillageCreated{WorldID: world, VillageID: b, PlayerID: pb, Name: "Gaulia"},
		&events.BattleResolved{WorldID: world, BattleID: uuid.New(), MovementID: uuid.New(), AttackerVillage: a, AttackerPlayer: pa, DefenderVillage: b, AttackerWon: true, ChiefOutcome: support.ChiefLoyaltyLowered, LoyaltyBefore: 100, LoyaltyAfter: 72, CatapultTargets: []int{20}, BuildingDamage: map[int]int{20: 2}, ResolvedTick: 900},
		&events.BattleResolved{WorldID: world, BattleID: uuid.New(), MovementID: uuid.New(), AttackerVillage: a, AttackerPlayer: pa, DefenderVillage: b, AttackerWon: true, ChiefOutcome: support.ChiefConquered, LoyaltyBefore: 72, LoyaltyAfter: 0, Conquered: true, ResolvedTick: 1000},
		// The conquest moved the village to the attacker before the
		// projection saw the battle; the report still reaches both.
		&events.VillageConquered{WorldID: world, VillageID: b, PreviousOwnerID: pb, NewOwnerID: pa},
	)
	mine, _ := HandleQuery(t.Context(), Query{PlayerID: pa})
	theirs, _ := HandleQuery(t.Context(), Query{PlayerID: pb})
	if len(mine.Data) != 2 || len(theirs.Data) != 2 {
		t.Fatalf("mine %d theirs %d", len(mine.Data), len(theirs.Data))
	}
	if msg := mine.Data[1].ChiefMessage(); msg != "The loyalty was lowered from 100 to 72." || mine.Data[1].CatapultTargets[0] != 20 {
		t.Errorf("first report: %q %+v", msg, mine.Data[1])
	}
	if msg := mine.Data[0].ChiefMessage(); msg != "Inhabitants of Gaulia village decided to join your empire." || !mine.Data[0].Conquered {
		t.Errorf("second report: %q", msg)
	}
	// After the conquest the village's reports go to its new owner.
	apply(&events.BattleResolved{WorldID: world, BattleID: uuid.New(), MovementID: uuid.New(), AttackerVillage: a, AttackerPlayer: pb, DefenderVillage: b, ResolvedTick: 1100})
	mine, _ = HandleQuery(t.Context(), Query{PlayerID: pa})
	if len(mine.Data) != 3 || mine.Data[0].AttackerSide {
		t.Errorf("new owner's reports: %+v", mine.Data)
	}
}

func TestScoutReports(t *testing.T) {
	_, apply := setup(t)
	world, a, b, pa, pb := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	apply(
		&events.VillageCreated{WorldID: world, VillageID: a, PlayerID: pa, Name: "Rome"},
		&events.VillageCreated{WorldID: world, VillageID: b, PlayerID: pb, Name: "Gaulia"},
		// Undetected: only the attacker learns anything.
		&events.SpyMissionCompleted{WorldID: world, MissionID: uuid.New(), MovementID: uuid.New(), AttackerVillage: a, AttackerPlayer: pa, DefenderVillage: b, DefenderPlayer: pb, Success: true, Option: support.ScoutResources, ScoutsSent: support.Troops{support.EquitesLegati: 3}, ResourcesFound: support.Resources{1, 2, 3, 4}, TroopsFound: support.Troops{support.Phalanx: 9}, ResolvedTick: 500},
	)
	mine, _ := HandleQuery(t.Context(), Query{PlayerID: pa})
	theirs, _ := HandleQuery(t.Context(), Query{PlayerID: pb})
	if len(mine.Data) != 1 || len(theirs.Data) != 0 {
		t.Fatalf("undetected: mine %d theirs %d", len(mine.Data), len(theirs.Data))
	}
	r := mine.Data[0]
	if !r.Scout || r.Title() != "Rome scouts Gaulia" || r.ResourcesFound != (support.Resources{1, 2, 3, 4}) || r.TroopsFound[support.Phalanx] != 9 || r.Defences != nil {
		t.Errorf("report = %+v", r)
	}
	// Detected, defences asked for: both get it, with the defences.
	apply(&events.SpyMissionCompleted{WorldID: world, MissionID: uuid.New(), MovementID: uuid.New(), AttackerVillage: a, AttackerPlayer: pa, DefenderVillage: b, DefenderPlayer: pb, Success: true, Detected: true, Option: support.ScoutDefences, DefensesFound: true, WallLevel: 5, ResidenceLevel: 3, CrannyCapacity: 400, ScoutsSent: support.Troops{support.EquitesLegati: 3}, ScoutsLost: support.Troops{support.EquitesLegati: 1}, ResolvedTick: 600})
	mine, _ = HandleQuery(t.Context(), Query{PlayerID: pa})
	theirs, _ = HandleQuery(t.Context(), Query{PlayerID: pb})
	if len(mine.Data) != 2 || len(theirs.Data) != 1 || theirs.Data[0].AttackerSide {
		t.Fatalf("detected: mine %d theirs %d", len(mine.Data), len(theirs.Data))
	}
	if d := mine.Data[0].Defences; d == nil || d.WallLevel != 5 || d.ResidenceLevel != 3 || d.CrannyCapacity != 400 || mine.Data[0].Attacker.Losses[support.EquitesLegati] != 1 {
		t.Errorf("defences report = %+v", mine.Data[0])
	}
	// Detected, but the loss ratio rounded to nothing: the defender's scouts
	// noticed nobody (Automation.php:2222-2237).
	apply(&events.SpyMissionCompleted{WorldID: world, MissionID: uuid.New(), MovementID: uuid.New(), AttackerVillage: a, AttackerPlayer: pa, DefenderVillage: b, DefenderPlayer: pb, Success: true, Detected: true, Option: support.ScoutResources, ScoutsSent: support.Troops{support.EquitesLegati: 3}, ScoutsLost: support.Troops{}, ResolvedTick: 650})
	mine, _ = HandleQuery(t.Context(), Query{PlayerID: pa})
	theirs, _ = HandleQuery(t.Context(), Query{PlayerID: pb})
	if len(mine.Data) != 3 || len(theirs.Data) != 1 {
		t.Fatalf("detected without losses: mine %d theirs %d", len(mine.Data), len(theirs.Data))
	}
	// All scouts died: the attacker's report tells nothing.
	apply(&events.SpyMissionCompleted{WorldID: world, MissionID: uuid.New(), MovementID: uuid.New(), AttackerVillage: a, AttackerPlayer: pa, DefenderVillage: b, DefenderPlayer: pb, Success: false, Detected: true, ScoutsSent: support.Troops{support.EquitesLegati: 3}, ScoutsLost: support.Troops{support.EquitesLegati: 3}, ResolvedTick: 700})
	mine, _ = HandleQuery(t.Context(), Query{PlayerID: pa})
	if r := mine.Data[0]; r.ScoutsSurvived || r.AttackerWon || len(r.TroopsFound) != 0 {
		t.Errorf("failed scouting report = %+v", r)
	}
}

func TestARaidOnAnOasisReportsToTheAttackerOnly(t *testing.T) {
	_ = Reset(context.Background())
	t.Cleanup(func() { _ = Reset(context.Background()) })
	p := &projector{}
	wid, oasis, attacker, attackerVillage := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	_ = p.onVillageCreated(context.Background(), &events.VillageCreated{WorldID: wid, VillageID: attackerVillage, PlayerID: attacker, Name: "Raiders"})
	_ = p.onOasisAnimalsSpawned(context.Background(), &events.OasisAnimalsSpawned{WorldID: wid, OasisID: oasis, Animals: support.Troops{support.Rat: 5}, Layout: 4})
	_ = p.onBattleResolved(context.Background(), &events.BattleResolved{WorldID: wid, BattleID: uuid.New(), MovementID: uuid.New(), AttackerVillage: attackerVillage, AttackerPlayer: attacker, DefenderVillage: oasis,
		AttackerTroopsBefore: support.Troops{support.Legionnaire: 10}, AttackerTroopsAfter: support.Troops{support.Legionnaire: 9}, DefenderTroopsBefore: support.Troops{support.Rat: 5}, DefenderTroopsAfter: support.Troops{}, AttackerWon: true, Raid: true, ResourcesLooted: support.Resources{100, 100, 100, 100}, ResolvedTick: 9})
	rm, err := HandleQuery(context.Background(), Query{PlayerID: attacker})
	if err != nil || len(rm.Data) != 1 {
		t.Fatalf("reports = %v, %v", rm, err)
	}
	r := rm.Data[0]
	if r.Title() != "Raiders raids "+support.OasisName || r.Defender.Losses[support.Rat] != 5 || r.Loot[0] != 100 || !r.AttackerSide {
		t.Errorf("report = %+v", r)
	}
	total := 0
	mu.RLock()
	for _, list := range reports {
		total += len(list)
	}
	mu.RUnlock()
	if total != 1 {
		t.Errorf("%d reports filed, want the attacker's only", total)
	}
}
