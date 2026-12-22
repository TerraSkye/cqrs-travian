package statistiken

import (
	"bytes"
	"testing"

	"cqrs-travian/engine/slices/statistics"
	statsui "cqrs-travian/engine/slices/statistics/ui"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"

	"github.com/google/uuid"
)

// TestPlayerRankingMatchesPHP compares the player ranking of a world with
// Golden as its only player with the one the legacy PHP game serves
// (testdata/php/statistiken.html, fetched by tools/php-reference).
func TestPlayerRankingMatchesPHP(t *testing.T) {
	golden1 := statistics.Row{Rank: 1, Player: statistics.Player{PlayerID: uuid.New(), Name: golden.Username, Tribe: support.Roman, Villages: 1, Population: 2}}
	d := pageData{
		WorldID:  golden.WorldID,
		Username: golden.Username,
		Village:  golden.Village(),
		Tab:      statsui.TabPlayers,
		Page:     &statistics.PageReadModel{Rows: []statistics.Row{golden1}, Start: 1, Total: 1, Highlight: 1, Viewer: &golden1},
	}
	var out bytes.Buffer
	if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/statistiken.html", out.String())
}
