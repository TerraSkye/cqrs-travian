package ui

import (
	"bytes"
	"cqrs-travian/infra/htmltest"
	"strings"
	"testing"
)

// The Rally Point overview has the structure of Templates/Build/16.tpl:
// the text menu, one troop_details table per party with its thead, units
// and infos, the bounty row on a returning party only, countdown ids
// without gaps, and nothing that nests a form or dangles a "#" link.
func TestRallyPointStructure(t *testing.T) {
	v := rallyFixture()
	var out bytes.Buffer
	if err := BuildingDetails("/w", v, 39, "", NewTimers(), Culture{}, Extras{}).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	doc := htmltest.Parse(t, out.String())
	htmltest.CheckLinks(t, doc)

	menu := doc.ByID("textmenu")
	if menu == nil {
		t.Fatal("no #textmenu")
	}
	links := menu.All("a", "")
	if len(links) != 3 || !links[0].HasClass("selected") || links[0].Text() != "Overview" || links[1].Text() != "Send troops" || links[2].Text() != "Combat Simulator" {
		t.Errorf("menu links = %d", len(links))
	}
	if href, _ := links[1].Attr("href"); href != "/w/a2b" {
		t.Errorf("Send troops → %q", href)
	}
	if href, _ := links[2].Attr("href"); href != "/w/warsim" {
		t.Errorf("Combat Simulator → %q", href)
	}

	// Two incoming (the attack, the returning raid), the own troops, one
	// stationed reinforcement, one party abroad, two on their way.
	tables := doc.All("table", "troop_details")
	if len(tables) != 7 {
		t.Fatalf("%d troop_details tables, want 7", len(tables))
	}
	goods := 0
	for i, table := range tables {
		heads := table.Children("thead")
		if len(heads) != 1 || len(heads[0].All("tr", "")) < 1 {
			t.Errorf("table %d: thead", i)
		}
		units := table.All("tbody", "units")
		if len(units) != 1 || len(units[0].Children("tr")) != 2 {
			t.Errorf("table %d: tbody.units with the sprites row and the counts row", i)
		} else if cells := units[0].Children("tr")[1].Children("td"); len(cells) != 10 {
			t.Errorf("table %d: %d unit cells, want 10", i, len(cells))
		}
		if len(table.All("tbody", "infos")) != 1 {
			t.Errorf("table %d: tbody.infos", i)
		}
		for _, g := range table.All("tbody", "goods") {
			goods++
			if !strings.Contains(table.Children("thead")[0].Text(), "Return from") {
				t.Errorf("table %d: a bounty on a party that is not returning", i)
			}
			if th := g.All("th", ""); len(th) != 1 || th[0].Text() != "Bounty" {
				t.Errorf("table %d: goods row", i)
			}
		}
	}
	if goods != 1 {
		t.Errorf("%d bounty rows, want 1 (the returning raid)", goods)
	}
	// The stationed Gauls show the Gaul units; the own troops the Roman ones.
	if imgs := tables[3].All("img", "u21"); len(imgs) != 1 {
		t.Errorf("the reinforcement from the Gaul town shows %d Phalanx sprites", len(imgs))
	}
	if imgs := tables[2].All("img", "u1"); len(imgs) != 1 {
		t.Errorf("the own troops show %d Legionnaire sprites", len(imgs))
	}
	// Four parties under way, four timers numbered 1..4.
	if ids := doc.TimerIDs(); len(ids) != 4 || !htmltest.Contiguous(ids) {
		t.Errorf("timer ids = %v", ids)
	}
	for _, h := range doc.All("h4", "") {
		if strings.HasPrefix(h.Text(), "Incoming troops") && h.Text() != "Incoming troops (2)" {
			t.Errorf("incoming heading %q", h.Text())
		}
	}
}
