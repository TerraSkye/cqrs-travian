package ui

import (
	"bytes"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"strings"
	"testing"
)

func TestFormShowsStockStorageAndTheTrade(t *testing.T) {
	v := &village_overview.Village{Resources: support.Resources{100, 200, 300, 400}}
	v.Slots[20] = village_overview.Slot{Type: support.Marketplace, Level: 3}
	v.Slots[21] = village_overview.Slot{Type: support.Warehouse, Level: 2}

	var out bytes.Buffer
	if err := Form("/w", v, 3, false, "").Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		`<h1>Marketplace <span class="level">Level 3</span></h1>`,
		`var summe=1000;var max123=1700;var max4=800;`,
		`<span id="org0">100</span>`, `<span id="org3">400</span>`, `<span id="org4">1000</span>`,
		`name="m2[]"`, `<span id="diff1">-200</span>`, `<span id="remain">1000</span>`,
		`action="/w/plus/npc"`, `Trade resources</a>`, `class="gold_g"`,
		`function portionOut()`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("form lacks %q", want)
		}
	}

	out.Reset()
	if err := Form("/w", v, 2, true, "").Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if html := out.String(); !strings.Contains(html, "NPC trade completed") || strings.Contains(html, `id="npc"`) {
		t.Errorf("after the trade: %s", html)
	}
}
