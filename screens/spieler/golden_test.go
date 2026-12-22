package spieler

import (
	"bytes"
	"testing"

	"cqrs-travian/engine/slices/statistics"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"
)

// TestOwnProfileMatchesPHP compares Golden's own profile with PHP's
// (testdata/php/spieler.html, spieler.php?uid=6 after `state troops`):
// rank 1, Romans, no alliance, one village of 3 inhabitants.
func TestOwnProfileMatchesPHP(t *testing.T) {
	v := golden.Equipped()
	d := pageData{
		WorldID: golden.WorldID, Username: golden.Username, Village: v, Own: true,
		Player:   statistics.Player{PlayerID: v.PlayerID, Name: golden.Username, Tribe: support.Roman, PopulationRank: 1},
		Villages: []village{{Name: v.Name, TileID: 20200, X: -1, Y: 0, Population: 3, IsCapital: true}},
	}
	var out bytes.Buffer
	if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/spieler.html", out.String())
}
