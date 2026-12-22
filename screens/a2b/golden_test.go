package a2b

import (
	"bytes"
	"testing"

	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"
)

// TestSendTroopsMatchesPHP compares the empty send form with PHP's after
// `php-reference state troops` (testdata/php/a2b.html): 10 Legionnaires
// at home, reinforcement preselected, no target.
func TestSendTroopsMatchesPHP(t *testing.T) {
	v := golden.Equipped()
	d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: v, Mission: missionReinforce}
	var out bytes.Buffer
	if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/a2b.html", out.String())
}
