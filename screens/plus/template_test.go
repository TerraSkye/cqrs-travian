package plus

import (
	"bytes"
	"cqrs-travian/engine/slices/gold_balance"
	"cqrs-travian/engine/slices/plus_features"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func renderPage(t *testing.T, d pageData) string {
	t.Helper()
	var out bytes.Buffer
	if err := page(d).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestTabsComposeTheMenuAndTheSlices(t *testing.T) {
	v := &village_overview.Village{Resources: support.Resources{750, 750, 750, 750}, Queue: []village_overview.QueueItem{{QueueID: uuid.New(), Slot: 1, BuildingType: support.Woodcutter, ToLevel: 2}}}
	v.Slots[20] = village_overview.Slot{Type: support.Marketplace, Level: 1}
	base := pageData{WorldID: "w", Username: "smoker", Village: v,
		Gold:     gold_balance.Account{Gold: 58, Entries: []gold_balance.Entry{{Description: "Package A", Amount: 60, Balance: 60}, {Description: "Finish construction", Amount: -2, Balance: 58}}},
		Features: plus_features.Features{Until: map[support.PlusFeature]int64{}},
	}

	tariffs := renderPage(t, base)
	for _, want := range []string{`<div id="content" class="plus">`, `<div id="textmenu">`, `href="/w/plus" class="selected"`, `Gold Shop`, `action="/w/plus/buy"`, `name="package" value="Package E"`, `id="header"`, `id="side_navi"`, `id="footer"`, `id="stime"`} {
		if !strings.Contains(tariffs, want) {
			t.Errorf("tariffs lack %q", want)
		}
	}

	base.Tab = tabGold
	gold := renderPage(t, base)
	for _, want := range []string{`href="/w/plus?id=3" class="selected"`, `You currently have <b>58</b> gold`, `action="/w/plus/finish"`, `<span>On</span>`, `href="/w/plus?id=npc"`} {
		if !strings.Contains(gold, want) {
			t.Errorf("gold page lacks %q", want)
		}
	}

	base.Tab = tabStatement
	statement := renderPage(t, base)
	for _, want := range []string{`Account Statement`, `Package A`, `Finish construction`, `>+60<`, `>-2<`} {
		if !strings.Contains(statement, want) {
			t.Errorf("statement lacks %q", want)
		}
	}

	base.Tab = tabAdvantages
	if adv := renderPage(t, base); !strings.Contains(adv, `id="plus_features"`) || !strings.Contains(adv, `id="gold_features"`) || !strings.Contains(adv, "NPC Merchant") {
		t.Error("advantages page lacks the feature tables")
	}

	base.Tab = tabNPC
	if npc := renderPage(t, base); !strings.Contains(npc, `id="npc"`) || !strings.Contains(npc, `action="/w/plus/npc"`) || strings.Contains(npc, `id="textmenu"`) {
		t.Error("NPC page lacks the merchant's form or shows the Plus menu")
	}
}

func TestCanFinishSkipsResidenceAndWonder(t *testing.T) {
	v := &village_overview.Village{Queue: []village_overview.QueueItem{{Slot: 25, BuildingType: support.Residence, ToLevel: 1}}}
	if canFinish(v) || canFinish(nil) {
		t.Error("a Residence alone can be finished")
	}
	v.Queue = append(v.Queue, village_overview.QueueItem{Slot: 1, BuildingType: support.Woodcutter, ToLevel: 2})
	if !canFinish(v) {
		t.Error("a field next to the Residence cannot be finished")
	}
	v.Slots[30] = village_overview.Slot{Type: support.WonderOfTheWorld, Level: 1}
	if canFinish(v) || hasMarket(v) {
		t.Error("a Wonder village can finish, or a Marketplace was found")
	}
}
