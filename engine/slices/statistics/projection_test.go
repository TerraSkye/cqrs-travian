package statistics

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func fold(t *testing.T, evts ...cqrs.Event) {
	t.Helper()
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	for _, e := range evts {
		if err := handler.Handle(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
}

func player(t *testing.T, world, id uuid.UUID) Player {
	t.Helper()
	rm, err := HandlePlayerQuery(t.Context(), PlayerQuery{WorldID: world, PlayerID: id})
	if err != nil || !rm.Found {
		t.Fatalf("player %s: %+v, %v", id, rm, err)
	}
	return rm.Data
}

func TestJoinedPlayerIsRankedWithNameAndTribe(t *testing.T) {
	world, p := uuid.New(), uuid.New()
	fold(t, &events.PlayerJoinedWorld{WorldID: world, PlayerID: p, Username: "smoker", Tribe: support.Teutons})
	got := player(t, world, p)
	if got.Name != "smoker" || got.Tribe != support.Teutons || got.PopulationRank != 1 || got.AttackRank != 1 || got.DefenceRank != 1 {
		t.Errorf("player = %+v", got)
	}
}

func TestVillagesAndPopulationFollowTheBuildings(t *testing.T) {
	world, p, v1, v2 := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	layout := [18]support.BuildingType{support.Woodcutter, support.ClayPit, support.IronMine, support.Cropland}
	fold(t,
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: p, Username: "a", Tribe: support.Roman},
		&events.VillageCreated{WorldID: world, PlayerID: p, VillageID: v1, Name: "one", ResourceFieldLayout: layout},
		&events.BuildingCompleted{WorldID: world, VillageID: v1, BuildingType: support.MainBuilding, Slot: 26, NewLevel: 1},
		&events.BuildingCompleted{WorldID: world, VillageID: v1, BuildingType: support.Woodcutter, Slot: 1, NewLevel: 1},
		&events.BuildingCompleted{WorldID: world, VillageID: v1, BuildingType: support.Woodcutter, Slot: 1, NewLevel: 2},
		&events.VillageFounded{WorldID: world, PlayerID: p, VillageID: v2, SourceVillage: v1, Name: "two"},
		&events.BuildingCompleted{WorldID: world, VillageID: v2, BuildingType: support.MainBuilding, Slot: 26, NewLevel: 3},
		&events.BuildingDemolished{WorldID: world, VillageID: v2, BuildingType: support.MainBuilding, Slot: 26, FromLevel: 3, ToLevel: 2},
		&events.BuildingDestroyed{WorldID: world, VillageID: v1, BuildingType: support.Woodcutter, Slot: 1, FromLevel: 2, ToLevel: 0},
	)
	want := int64(support.Population(support.MainBuilding, 1) + support.Population(support.MainBuilding, 2))
	got := player(t, world, p)
	if got.Villages != 2 || got.Population != want {
		t.Errorf("villages %d population %d, want 2 and %d", got.Villages, got.Population, want)
	}
	villages, _ := HandleVillagePageQuery(t.Context(), VillagePageQuery{WorldID: world, VillageID: v1})
	if len(villages.Rows) != 2 || villages.Rows[0].Name != "two" || villages.Rows[0].Population != int64(support.Population(support.MainBuilding, 2)) || villages.Rows[0].OwnerName != "a" {
		t.Errorf("village ranking = %+v", villages.Rows)
	}
}

func TestBattlePointsAreTheUpkeepOfTheUnitsKilled(t *testing.T) {
	world, pa, pb, va, vb := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	fold(t,
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: pa, Username: "att", Tribe: support.Roman},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: pb, Username: "def", Tribe: support.Gual},
		&events.VillageCreated{WorldID: world, PlayerID: pa, VillageID: va, Name: "A"},
		&events.VillageCreated{WorldID: world, PlayerID: pb, VillageID: vb, Name: "B"},
		&events.BattleResolved{
			WorldID: world, BattleID: uuid.New(), AttackerVillage: va, AttackerPlayer: pa, DefenderVillage: vb, Raid: true,
			AttackerTroopsBefore: support.Troops{support.Legionnaire: 10, support.EquitesCaesaris: 2},
			AttackerTroopsAfter:  support.Troops{support.Legionnaire: 7, support.EquitesCaesaris: 2},
			// the defender's own 5 Phalanx and 4 stationed Clubswingers
			DefenderTroopsBefore: support.Troops{support.Phalanx: 5, support.Clubswinger: 4},
			DefenderTroopsAfter:  support.Troops{support.Phalanx: 1, support.Clubswinger: 0},
			ResourcesLooted:      support.Resources{100, 50, 25, 0},
		},
	)
	att, def := player(t, world, pa), player(t, world, pb)
	wantAttack := int64(4*support.Phalanx.Upkeep() + 4*support.Clubswinger.Upkeep())
	wantDefence := int64(3 * support.Legionnaire.Upkeep())
	if att.AttackPoints != wantAttack || att.DefencePoints != 0 || att.RaidedResources != 175 {
		t.Errorf("attacker = %+v, want %d attack points and 175 raided", att, wantAttack)
	}
	if def.DefencePoints != wantDefence || def.AttackPoints != 0 || def.RaidedResources != -175 {
		t.Errorf("defender = %+v, want %d defence points and -175 raided", def, wantDefence)
	}
	if att.AttackRank != 1 || def.AttackRank != 2 || def.DefenceRank != 1 || att.DefenceRank != 2 {
		t.Errorf("ranks: attacker %+v defender %+v", att, def)
	}
}

// The alliances earn what their members earn while members: the
// attacker's alliance the attack points and the loot, the defender's the
// defence points, less the loot; the weekly medals reset the week's.
func TestAlliancePoints(t *testing.T) {
	world, pa, pb, va, vb, red, blue := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	battle := &events.BattleResolved{
		WorldID: world, BattleID: uuid.New(), AttackerVillage: va, AttackerPlayer: pa, DefenderVillage: vb,
		AttackerTroopsBefore: support.Troops{support.Legionnaire: 10}, AttackerTroopsAfter: support.Troops{support.Legionnaire: 8},
		DefenderTroopsBefore: support.Troops{support.Phalanx: 5}, DefenderTroopsAfter: support.Troops{support.Phalanx: 2},
		ResourcesLooted: support.Resources{10, 10, 10, 10},
	}
	fold(t,
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: pa, Username: "att"},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: pb, Username: "def"},
		&events.VillageCreated{WorldID: world, PlayerID: pa, VillageID: va},
		&events.VillageCreated{WorldID: world, PlayerID: pb, VillageID: vb},
		battle, // before either alliance: theirs alone
		&events.AllianceCreated{WorldID: world, AllianceID: red, FounderID: pa, Tag: "RED"},
		&events.AllianceCreated{WorldID: world, AllianceID: blue, FounderID: pb, Tag: "BLU"},
		battle,
	)
	top, _ := HandleAllianceTop10Query(t.Context(), AllianceTop10Query{WorldID: world})
	attack, defence := int64(3*support.Phalanx.Upkeep()), int64(2*support.Legionnaire.Upkeep())
	if len(top.Attackers) != 2 || top.Attackers[0].Tag != "RED" || top.Attackers[0].WeekAttack != attack || top.Attackers[0].AttackPoints != attack || top.Attackers[0].RaidedResources != 40 {
		t.Errorf("attackers %+v", top.Attackers)
	}
	if top.Defenders[0].Tag != "BLU" || top.Defenders[0].WeekDefence != defence || top.Robbers[1].Tag != "BLU" || top.Robbers[1].RaidedResources != -40 {
		t.Errorf("defenders %+v, robbers %+v", top.Defenders, top.Robbers)
	}
	// Equal points: the newer alliance first (id DESC).
	if top.Attackers[1].Tag != "BLU" || top.Defenders[1].Tag != "RED" {
		t.Errorf("order %+v %+v", top.Attackers, top.Defenders)
	}
	if err := NewProjector().Handle(t.Context(), &events.MedalsAwarded{WorldID: world, Week: 1}); err != nil {
		t.Fatal(err)
	}
	top, _ = HandleAllianceTop10Query(t.Context(), AllianceTop10Query{WorldID: world})
	if a := top.Attackers[1]; a.Tag != "RED" || a.WeekAttack != 0 || a.RaidedResources != 0 || a.AttackPoints != attack {
		t.Errorf("after the medals %+v", a)
	}
}

func TestConquestMovesTheVillage(t *testing.T) {
	world, pa, pb, v := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	fold(t,
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: pa, Username: "a", Tribe: support.Roman},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: pb, Username: "b", Tribe: support.Roman},
		&events.VillageCreated{WorldID: world, PlayerID: pa, VillageID: v, Name: "taken"},
		&events.BuildingCompleted{WorldID: world, VillageID: v, BuildingType: support.MainBuilding, Slot: 26, NewLevel: 5},
		&events.VillageConquered{WorldID: world, VillageID: v, PreviousOwnerID: pa, NewOwnerID: pb},
	)
	a, b := player(t, world, pa), player(t, world, pb)
	pop := int64(support.Population(support.MainBuilding, 5))
	if a.Villages != 0 || a.Population != 0 || b.Villages != 1 || b.Population != pop || b.PopulationRank != 1 {
		t.Errorf("a = %+v, b = %+v", a, b)
	}
}

func TestWorldEndedForgetsTheWorld(t *testing.T) {
	world, p := uuid.New(), uuid.New()
	fold(t,
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: p, Username: "a", Tribe: support.Roman},
		&events.WorldEnded{WorldID: world},
	)
	rm, _ := HandlePlayerQuery(t.Context(), PlayerQuery{WorldID: world, PlayerID: p})
	if rm.Found {
		t.Errorf("still ranked after the world ended: %+v", rm.Data)
	}
}

func TestGeneralCountsPlayersPerTribe(t *testing.T) {
	world := uuid.New()
	fold(t,
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: uuid.New(), Username: "a", Tribe: support.Roman},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: uuid.New(), Username: "b", Tribe: support.Roman},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: uuid.New(), Username: "c", Tribe: support.Gual},
	)
	rm, _ := HandleGeneralQuery(t.Context(), GeneralQuery{WorldID: world})
	if rm.Players != 3 || rm.Romans != 2 || rm.Gauls != 1 || rm.Teutons != 0 {
		t.Errorf("general = %+v", rm)
	}
}
