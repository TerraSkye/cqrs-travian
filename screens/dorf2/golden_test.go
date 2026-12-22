package dorf2

import (
	"bytes"
	"testing"

	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"
)

// TestDorf2MatchesPHP compares the village centre with the one the legacy
// PHP game serves (testdata/php/dorf2.html, fetched by tools/php-reference)
// for the same new village.
func TestDorf2MatchesPHP(t *testing.T) {
	v := golden.Village()
	d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: v, Villages: golden.Villages(v)}
	var out bytes.Buffer
	if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/dorf2.html", out.String())
}

// TestDorf2EquippedMatchesPHP compares the village centre with the rally
// point built and the Woodcutter upgrading (testdata/php/
// dorf2_equipped.html, after `state troops` and `state queue`).
func TestDorf2EquippedMatchesPHP(t *testing.T) {
	v := golden.Equipped()
	d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: v, Villages: golden.Villages(v)}
	var out bytes.Buffer
	if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/dorf2_equipped.html", out.String())
}
