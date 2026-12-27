package dorf1

import (
	"bytes"
	"cqrs-travian/engine/economy"
	"cqrs-travian/engine/slices/player_villages"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"
	"cqrs-travian/screens/layout"
	"testing"

	"github.com/google/uuid"
)

// TestDorf1MatchesPHP compares the resource field overview with the one the
// legacy PHP game serves (testdata/php/dorf1.html, fetched by
// tools/php-reference for a new Roman player "Golden" on resource layout 3),
// for the same new village: every field at level 0, the Main Building at
// level 1, 750 of everything in an 800 storage; and the same player: no
// Plus, no gold, the welcome message unread.
func TestDorf1MatchesPHP(t *testing.T) {
	v := &village_overview.Village{
		Village: economy.Village{
			Tribe:   support.Roman,
			Speed:   1,
			Balance: support.Resources{750, 750, 750, 750},
		},
		VillageID: uuid.New(),
		Name:      "Golden's village",
		IsCapital: true,
		Loyalty:   100,
		Resources: support.Resources{750, 750, 750, 750},
	}
	for i, tt := range support.ResourceFieldLayout(3) {
		v.Slots[i+1] = village_overview.Slot{Type: tt}
	}
	v.Slots[26] = village_overview.Slot{Type: support.MainBuilding, Level: 1}

	d := pageData{
		WorldID:  "w",
		Username: "Golden",
		Village:  v,
		Villages: []player_villages.Village{{VillageID: v.VillageID, Name: v.Name, IsCapital: true}},
	}
	var out bytes.Buffer
	ctx := layout.WithChrome(t.Context(), layout.Chrome{Unread: layout.Unread{Messages: true}, Hour: golden.Noon()})
	if err := page(d).Render(ctx, &out); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/dorf1.html", out.String())
}

// Below 100% the loyalty shows in the heading, green above a third and red
// from there down (dorf1.php); at 100% it doesn't show.
func TestDorf1ShowsLoweredLoyalty(t *testing.T) {
	for _, tt := range []struct {
		loyalty int
		class   string
	}{{100, ""}, {50, "gr"}, {33, "re"}} {
		v := &village_overview.Village{Village: economy.Village{Tribe: support.Roman, Speed: 1}, Name: "v", Loyalty: tt.loyalty}
		for i, ft := range support.ResourceFieldLayout(7) {
			v.Slots[i+1] = village_overview.Slot{Type: ft}
		}
		var out bytes.Buffer
		if err := page(pageData{WorldID: "w", Village: v}).Render(t.Context(), &out); err != nil {
			t.Fatal(err)
		}
		doc := htmltest.Parse(t, out.String())
		div := doc.ByID("loyality")
		switch {
		case tt.class == "" && div != nil:
			t.Errorf("loyalty %d shows %q", tt.loyalty, div.Text())
		case tt.class != "" && (div == nil || !div.HasClass(tt.class)):
			t.Errorf("loyalty %d: want div#loyality.%s", tt.loyalty, tt.class)
		}
		if m := doc.ByID("village_map"); m == nil || !m.HasClass("f7") {
			t.Errorf("village map not drawn on layout f7")
		}
	}
}

// TestDorf1EquippedMatchesPHP compares the overview after `php-reference
// state troops` and `state queue` (testdata/php/dorf1_equipped.html): the
// Woodcutter upgrading in the queue, 10 Legionnaires in the troop list.
func TestDorf1EquippedMatchesPHP(t *testing.T) {
	v := golden.Equipped()
	d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: v, Villages: golden.Villages(v)}
	var out bytes.Buffer
	if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/dorf1_equipped.html", out.String())
}

// TestDorf1WaitingLoopMatchesPHP compares the overview with a job in the
// waiting loop (`state plus`, `state queue` twice: testdata/php/
// dorf1_loop.html): the Woodcutter to level 2 marked "(waiting loop)".
func TestDorf1WaitingLoopMatchesPHP(t *testing.T) {
	v := golden.Looped(true)
	d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: v, Villages: golden.Villages(v)}
	var out bytes.Buffer
	if err := page(d).Render(golden.PlusContext(t.Context()), &out); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/dorf1_loop.html", out.String())
}
