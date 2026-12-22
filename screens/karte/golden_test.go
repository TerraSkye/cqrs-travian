package karte

import (
	"strings"
	"testing"

	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"
)

// TestMapMatchesPHP compares the map page's structure with the one the
// legacy PHP game serves (testdata/php/karte.html, fetched by
// tools/php-reference around Golden's village). The terrain differs (the
// fixture is all t3), so the tiles' classes and titles do too.
func TestMapMatchesPHP(t *testing.T) {
	d := fixture()
	d.Village = golden.Village()
	d.WorldId = golden.WorldID
	var sb strings.Builder
	if err := page(d).Render(golden.Context(t.Context()), &sb); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/karte.html", sb.String())
}
