package warsim

import (
	"bytes"
	"net/url"
	"testing"

	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"
)

// TestWarsimMatchesPHP compares the combat simulator with the pages the
// legacy game serves for the same form (tools/php-reference fetch
// warsim.php '<form>'): the empty choice, the forms for Romans against
// Romans and Nature, and the result of a Roman attack with rams and
// catapults on a walled Roman village.
func TestWarsimMatchesPHP(t *testing.T) {
	result, _ := url.ParseQuery("a1_v=1&a2_v1=1&ktyp=0&uid=1&a1_1=100&f1_1=0&a1_7=10&a1_8=10&ew1=100&a2_1=50&a2_2=20&f2_1=0&f2_2=0&ew2=100&stonemason=0&wall1=5&palast=10&kata=10&h_off_bonus=0&h_off=0&h_def_bonus=0&s1=ok")
	form, _ := url.ParseQuery("a1_v=1&a2_v1=1&a2_v4=1&ktyp=0&uid=1&s1=ok")
	cases := []struct {
		golden  string
		targets []int
		values  url.Values
	}{
		{"testdata/php/warsim.html", nil, url.Values{}},
		{"testdata/php/warsim_form.html", []int{1, 4}, form},
		{"testdata/php/warsim_result.html", []int{1}, result},
	}
	for _, c := range cases {
		t.Run(c.golden, func(t *testing.T) {
			d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: golden.Village(), Tribe: 1, Targets: c.targets, Values: c.values}
			d.Result = simulate(d)
			var out bytes.Buffer
			if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
				t.Fatal(err)
			}
			htmltest.CompareGolden(t, c.golden, out.String())
		})
	}
}

// The simulation is the game's battle (support.Battle), fought again
// behind the lower wall as procSim did. The legacy simulator showed 48
// Legionnaires dead, the wall at 0 and the target at 7 for this battle
// (warsim_result.html): there every ram and catapult sent hits
// (Battle.php:552-553 divides the loss ratio by 100 again, so none of
// them die first); the port's battle counts only the survivors, an open
// decision of the iteration 33 review. With all ten engines firing,
// support.Battle gives exactly the legacy figures.
func TestSimulationIsTheGamesBattle(t *testing.T) {
	values, _ := url.ParseQuery("a1_1=100&a1_7=10&a1_8=10&ew1=100&a2_1=50&a2_2=20&ew2=100&wall1=5&palast=10&kata=10")
	r := simulate(pageData{Tribe: 1, Targets: []int{1}, Values: values})
	if r == nil {
		t.Fatal("no result")
	}
	if dead(100, r.AttackerLoss) != 54 || dead(10, r.AttackerLoss) != 5 || dead(50, r.DefenderLoss) != 50 {
		t.Errorf("losses %.4f / %.4f", r.AttackerLoss, r.DefenderLoss)
	}
	if !r.Rams || r.WallBefore != 5 || r.WallAfter != 3 || !r.Catapults || r.TargetBefore != 10 || r.TargetAfter != 9 {
		t.Errorf("siege %+v", r)
	}
	// No troops: no result; a raid leaves the siege to the hints.
	if simulate(pageData{Tribe: 1, Targets: []int{1}, Values: url.Values{"a2_1": {"5"}}}) != nil {
		t.Errorf("a result without attackers")
	}
}

// The oasis page's link (warsim?target=4&u31=..) opens the forms with
// Nature ticked and the animals filled in.
func TestTheOasisLinkFillsInNature(t *testing.T) {
	values := url.Values{}
	values.Set("a2_31", "7")
	d := pageData{WorldID: golden.WorldID, Village: golden.Village(), Tribe: 1, Targets: []int{nature}, Values: values}
	var out bytes.Buffer
	if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
		t.Fatal(err)
	}
	doc := htmltest.Parse(t, out.String())
	if v, _ := doc.ByID("defender").Inputs()["a2_31"].Attr("value"); v != "7" {
		t.Errorf("rats = %q", v)
	}
	if _, ok := doc.ByID("defender").Inputs()["f2_31"]; ok {
		t.Errorf("Nature has no Armoury")
	}
}
