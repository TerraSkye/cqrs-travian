package build

import (
	"bytes"
	"fmt"
	"testing"

	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"
)

// TestBuildMatchesPHP compares the build page of Golden's new village with
// the ones the legacy PHP game serves (testdata/php/build_<slot>.html,
// fetched by tools/php-reference): a resource field at level 0 (1), an
// empty building site (19), the Main Building (26) and the rally point's
// site (39).
func TestBuildMatchesPHP(t *testing.T) {
	for _, slot := range []int{1, 19, 26, 39} {
		t.Run(fmt.Sprint(slot), func(t *testing.T) {
			v := golden.Village()
			d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: v, Slot: slot}
			d.Villages = golden.Villages(v)
			d.Culture.Villages = len(d.Villages)
			var out bytes.Buffer
			if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
				t.Fatal(err)
			}
			htmltest.CompareGolden(t, fmt.Sprintf("testdata/php/build_%d.html", slot), out.String())
		})
	}
}

// TestBuildEquippedMatchesPHP compares the build pages after `state troops`
// and `state queue` (testdata/php/build_<slot>_equipped.html): the
// Woodcutter upgrading (1) and the rally point with 10 Legionnaires at
// home (39).
func TestBuildEquippedMatchesPHP(t *testing.T) {
	for _, slot := range []int{1, 39} {
		t.Run(fmt.Sprint(slot), func(t *testing.T) {
			v := golden.Equipped()
			d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: v, Slot: slot}
			d.Villages = golden.Villages(v)
			d.Culture.Villages = len(d.Villages)
			var out bytes.Buffer
			if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
				t.Fatal(err)
			}
			htmltest.CompareGolden(t, fmt.Sprintf("testdata/php/build_%d_equipped.html", slot), out.String())
		})
	}
}

// TestBuildTownMatchesPHP compares the build pages of the town buildings
// after `state town` and `state troops` (testdata/php/build_<slot>_town.html).
func TestBuildTownMatchesPHP(t *testing.T) {
	for slot := 19; slot <= 26; slot++ {
		t.Run(fmt.Sprint(slot), func(t *testing.T) {
			v := golden.Town()
			d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: v, Slot: slot}
			d.Villages = golden.Villages(v)
			d.Culture.Villages = len(d.Villages)
			var out bytes.Buffer
			if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
				t.Fatal(err)
			}
			htmltest.CompareGolden(t, fmt.Sprintf("testdata/php/build_%d_town.html", slot), out.String())
		})
	}
}

// TestWaitingLoopMatchesPHP compares the Woodcutter's page with the Plus
// account running after `state plus` and `state queue`: the next level
// offered in the waiting loop (build_1_loop.html); and after a second
// `state queue`, with the loop taken (build_1_looped.html).
func TestWaitingLoopMatchesPHP(t *testing.T) {
	for name, waiting := range map[string]bool{"build_1_loop": false, "build_1_looped": true} {
		t.Run(name, func(t *testing.T) {
			v := golden.Looped(waiting)
			d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: v, Slot: 1}
			d.Villages = golden.Villages(v)
			d.Culture.Villages = len(d.Villages)
			var out bytes.Buffer
			if err := page(d).Render(golden.PlusContext(t.Context()), &out); err != nil {
				t.Fatal(err)
			}
			htmltest.CompareGolden(t, "testdata/php/"+name+".html", out.String())
		})
	}
}
