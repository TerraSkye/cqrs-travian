package statistics

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"fmt"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// fortyFive seeds 45 players, "p1" the largest down to "p45": player i
// has 46-i Woodcutters at level 1 over two villages. The Romans are the
// odd ones. It returns the world and the players by name.
func fortyFive(t *testing.T) (uuid.UUID, map[string]uuid.UUID) {
	t.Helper()
	world := uuid.New()
	ids := make(map[string]uuid.UUID)
	var evts []cqrs.Event
	for i := 1; i <= 45; i++ {
		name := fmt.Sprintf("p%d", i)
		ids[name] = uuid.New()
		villages := []uuid.UUID{uuid.New(), uuid.New()}
		tribe := support.Teutons
		if i%2 == 1 {
			tribe = support.Roman
		}
		evts = append(evts,
			&events.PlayerJoinedWorld{WorldID: world, PlayerID: ids[name], Username: name, Tribe: tribe},
			&events.VillageCreated{WorldID: world, PlayerID: ids[name], VillageID: villages[0], Name: name},
			&events.VillageCreated{WorldID: world, PlayerID: ids[name], VillageID: villages[1], Name: name + "b"},
		)
		for n := 0; n < 46-i; n++ {
			evts = append(evts, &events.BuildingCompleted{WorldID: world, VillageID: villages[n/30], BuildingType: support.Woodcutter, Slot: n%30 + 1, NewLevel: 1})
		}
	}
	fold(t, evts...)
	return world, ids
}

func ranks(rows []Row) (first, last int) {
	if len(rows) == 0 {
		return 0, 0
	}
	return rows[0].Rank, rows[len(rows)-1].Rank
}

func TestPageHoldsTheViewer(t *testing.T) {
	world, ids := fortyFive(t)
	rm, err := HandlePageQuery(t.Context(), PageQuery{WorldID: world, ViewerID: ids["p33"]})
	if err != nil {
		t.Fatal(err)
	}
	first, last := ranks(rm.Rows)
	if rm.Start != 21 || first != 21 || last != 40 || rm.Highlight != 33 || rm.Total != 45 || rm.Viewer == nil || rm.Viewer.Name != "p33" {
		t.Errorf("page = start %d rows %d-%d highlight %d total %d viewer %+v", rm.Start, first, last, rm.Highlight, rm.Total, rm.Viewer)
	}
	if !rm.HasBack() || !rm.HasForward() {
		t.Errorf("middle page: back %v forward %v", rm.HasBack(), rm.HasForward())
	}
	if rm.Rows[0].Name != "p21" || rm.Rows[0].Population != int64(25*support.Population(support.Woodcutter, 1)) || rm.Rows[12].Name != "p33" {
		t.Errorf("rows = %+v", rm.Rows)
	}
}

func TestPageByRankAndTheEdges(t *testing.T) {
	world, ids := fortyFive(t)
	for _, tc := range []struct {
		rank, start, highlight int
		back, forward          bool
	}{
		{1, 1, 1, false, true},
		{20, 1, 20, false, true},
		{21, 21, 21, true, true},
		{41, 41, 41, true, false},
		{45, 41, 45, true, false},
		{99, 41, 45, true, false}, // past the end: the last rank (Ranking.php:168-170)
	} {
		rm, _ := HandlePageQuery(t.Context(), PageQuery{WorldID: world, ViewerID: ids["p1"], Rank: tc.rank})
		if rm.Start != tc.start || rm.Highlight != tc.highlight || rm.HasBack() != tc.back || rm.HasForward() != tc.forward {
			t.Errorf("rank %d: start %d highlight %d back %v forward %v", tc.rank, rm.Start, rm.Highlight, rm.HasBack(), rm.HasForward())
		}
	}
	// a short ranking has no pager at all (ranksearch.tpl:18-19)
	small := uuid.New()
	fold(t, &events.PlayerJoinedWorld{WorldID: small, PlayerID: uuid.New(), Username: "only", Tribe: support.Roman})
	rm, _ := HandlePageQuery(t.Context(), PageQuery{WorldID: small})
	if rm.HasBack() || rm.HasForward() || rm.Start != 1 || rm.Highlight != 0 || len(rm.Rows) != 1 || rm.SearchValue() != 1 {
		t.Errorf("one player: %+v", rm)
	}
}

func TestSearchByName(t *testing.T) {
	world, ids := fortyFive(t)
	rm, _ := HandlePageQuery(t.Context(), PageQuery{WorldID: world, ViewerID: ids["p1"], Name: "p44"})
	if rm.Start != 41 || rm.Highlight != 44 || rm.NotFound != "" || rm.SearchValue() != 44 {
		t.Errorf("found: start %d highlight %d notfound %q", rm.Start, rm.Highlight, rm.NotFound)
	}
	// unknown name: the error, nothing highlighted, the viewer's page kept
	rm, _ = HandlePageQuery(t.Context(), PageQuery{WorldID: world, ViewerID: ids["p30"], Name: "nobody"})
	if rm.NotFound != "nobody" || rm.Highlight != 0 || rm.Start != 21 || rm.SearchValue() != 21 {
		t.Errorf("not found: %+v", rm)
	}
}

func TestTribeRankingNumbersFromOne(t *testing.T) {
	world, ids := fortyFive(t)
	rm, _ := HandlePageQuery(t.Context(), PageQuery{WorldID: world, ViewerID: ids["p5"], Tribe: support.Roman})
	if rm.Total != 23 || rm.Highlight != 3 || rm.Start != 1 || rm.Rows[0].Name != "p1" || rm.Rows[1].Name != "p3" || rm.Rows[2].Rank != 3 {
		t.Errorf("romans: total %d highlight %d rows %+v", rm.Total, rm.Highlight, rm.Rows[:3])
	}
	// the overall rank of the viewer stays the world rank
	if rm.Viewer.PopulationRank != 5 {
		t.Errorf("viewer world rank = %d", rm.Viewer.PopulationRank)
	}
}

func TestOrderTiesAndRankings(t *testing.T) {
	world, a, b, c := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	va, vb, vc := uuid.New(), uuid.New(), uuid.New()
	fold(t,
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: a, Username: "a", Tribe: support.Roman},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: b, Username: "b", Tribe: support.Roman},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: c, Username: "c", Tribe: support.Roman},
		&events.VillageCreated{WorldID: world, PlayerID: a, VillageID: va},
		&events.VillageCreated{WorldID: world, PlayerID: b, VillageID: vb},
		&events.VillageCreated{WorldID: world, PlayerID: c, VillageID: vc},
		&events.VillageCreated{WorldID: world, PlayerID: c, VillageID: uuid.New()},
		// a and c share the population; c has more villages
		&events.BuildingCompleted{WorldID: world, VillageID: va, BuildingType: support.Woodcutter, Slot: 1, NewLevel: 1},
		&events.BuildingCompleted{WorldID: world, VillageID: vc, BuildingType: support.Woodcutter, Slot: 1, NewLevel: 1},
		// b kills 3 legionnaires defending, a kills 1 phalanx attacking
		&events.BattleResolved{WorldID: world, BattleID: uuid.New(), AttackerVillage: va, AttackerPlayer: a, DefenderVillage: vb,
			AttackerTroopsBefore: support.Troops{support.Legionnaire: 3}, AttackerTroopsAfter: support.Troops{},
			DefenderTroopsBefore: support.Troops{support.Phalanx: 1}, DefenderTroopsAfter: support.Troops{}},
	)
	pop, _ := HandlePageQuery(t.Context(), PageQuery{WorldID: world})
	if pop.Rows[0].Name != "c" || pop.Rows[1].Name != "a" || pop.Rows[2].Name != "b" {
		t.Errorf("population order = %v %v %v", pop.Rows[0].Name, pop.Rows[1].Name, pop.Rows[2].Name)
	}
	att, _ := HandlePageQuery(t.Context(), PageQuery{WorldID: world, Ranking: ByAttack})
	// a has the points; then c before b on population, both without points
	if att.Rows[0].Name != "a" || att.Rows[1].Name != "c" || att.Rows[2].Name != "b" || att.Rows[0].AttackPoints != 1 {
		t.Errorf("attack order = %+v", att.Rows)
	}
	def, _ := HandlePageQuery(t.Context(), PageQuery{WorldID: world, Ranking: ByDefence})
	if def.Rows[0].Name != "b" || def.Rows[0].DefencePoints != 3 || def.Rows[1].Name != "c" || def.Rows[2].Name != "a" {
		t.Errorf("defence order = %+v", def.Rows)
	}
}

func TestTop10AndTheViewersPlace(t *testing.T) {
	world, ids := fortyFive(t)
	// p45 kills a lot defending; everyone else has nothing
	handler := NewProjector()
	village := uuid.New()
	for _, e := range []cqrs.Event{
		&events.VillageCreated{WorldID: world, PlayerID: ids["p45"], VillageID: village, Name: "fort"},
		&events.BattleResolved{WorldID: world, BattleID: uuid.New(), AttackerVillage: uuid.New(), AttackerPlayer: ids["p1"], DefenderVillage: village,
			AttackerTroopsBefore: support.Troops{support.Legionnaire: 50}, AttackerTroopsAfter: support.Troops{support.Legionnaire: 10},
			DefenderTroopsBefore: support.Troops{support.Phalanx: 10}, DefenderTroopsAfter: support.Troops{support.Phalanx: 8}},
	} {
		if err := handler.Handle(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	rm, err := HandleTop10Query(t.Context(), Top10Query{WorldID: world, ViewerID: ids["p20"]})
	if err != nil {
		t.Fatal(err)
	}
	if len(rm.Defenders) != 10 || rm.Defenders[0].Name != "p45" || rm.Defenders[0].DefencePoints != 40 || rm.Defenders[0].Rank != 1 {
		t.Errorf("defenders = %+v", rm.Defenders)
	}
	if rm.Attackers[0].Name != "p1" || rm.Attackers[0].AttackPoints != 2 {
		t.Errorf("attackers = %+v", rm.Attackers)
	}
	// the viewer has no points and sits far down: place "?" (0)
	if rm.ViewerDefence == nil || rm.ViewerDefence.Rank != 0 || rm.ViewerDefence.Name != "p20" {
		t.Errorf("viewer defence = %+v", rm.ViewerDefence)
	}
	top, _ := HandleTop10Query(t.Context(), Top10Query{WorldID: world, ViewerID: ids["p45"]})
	if top.ViewerDefence == nil || top.ViewerDefence.Rank != 1 {
		t.Errorf("p45's place = %+v", top.ViewerDefence)
	}
	// The weekly medals start the week's points again; the all-time
	// points stay.
	if err := handler.Handle(t.Context(), &events.MedalsAwarded{WorldID: world, Week: 1}); err != nil {
		t.Fatal(err)
	}
	week, _ := HandleTop10Query(t.Context(), Top10Query{WorldID: world, ViewerID: ids["p45"]})
	if week.Defenders[0].WeekDefence != 0 || week.Defenders[0].DefencePoints == 0 || week.Attackers[0].WeekAttack != 0 || week.Attackers[0].RaidedResources != 0 {
		t.Errorf("after the medals: %+v / %+v", week.Defenders[0], week.Attackers[0])
	}
}
