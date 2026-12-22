package plus

import (
	"bytes"
	"testing"

	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"
)

// TestPlusMatchesPHP compares the Plus page of Golden, without gold or
// Plus, with the one the legacy PHP game serves (testdata/php/plus.html,
// fetched by tools/php-reference).
func TestPlusMatchesPHP(t *testing.T) {
	d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: golden.Village()}
	var out bytes.Buffer
	if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/plus.html", out.String())
}
