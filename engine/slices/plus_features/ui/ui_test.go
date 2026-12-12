package ui

import (
	"bytes"
	"cqrs-travian/engine/slices/plus_features"
	"cqrs-travian/engine/support"
	"strings"
	"testing"
)

func render(t *testing.T, p Page) string {
	t.Helper()
	var out bytes.Buffer
	if err := Functions(p).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestFunctionsShowActivateExtendAndTooLittleGold(t *testing.T) {
	features := plus_features.Features{
		Until:       map[support.PlusFeature]int64{support.PlusAccount: 100 + 86400 + 3600 + 120, support.CropBonus: 50},
		CurrentTick: 100,
	}
	html := render(t, Page{WorldPath: "/w", Gold: 10, Features: features, CanFinish: true, HasMarket: true})
	for _, want := range []string{
		`class="plusFunctions"`, `<th colspan="5">Plus function</th>`,
		`Remaining: <b>1</b> days <b>1</b> hours <b>2</b> mins`,
		`action="/w/plus/activate"`, `name="feature" value="plus"`, `<span>Extend</span>`,
		`name="feature" value="crop"`, `<span>Activate</span>`,
		`7 Days`, `class="gold" alt="Gold" title="Gold">10`, `class="gold" alt="Gold" title="Gold">5`,
		`action="/w/plus/finish"`, `<span>On</span>`,
		`href="/w/plus?id=npc"`, `<span>NPC</span>`,
		`Travian Gold Club`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("gold page lacks %q", want)
		}
	}

	// With 4 gold nothing but finishing and the NPC merchant is affordable.
	html = render(t, Page{WorldPath: "/w", Gold: 4, Features: features, CanFinish: false, HasMarket: false})
	if strings.Count(html, "too little gold") != 5 || strings.Contains(html, "/plus/activate") {
		t.Errorf("with 4 gold: %s", html)
	}
	for _, want := range []string{"nothing to finish", "build a Marketplace first"} {
		if !strings.Contains(html, want) {
			t.Errorf("with 4 gold the page lacks %q", want)
		}
	}
}
