package reports

import (
	"bytes"
	"strings"
	"testing"

	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"

	"github.com/google/uuid"
)

func renderDetail(t *testing.T, r battle_reports.Report) htmltest.Node {
	t.Helper()
	d := pageData{WorldID: golden.WorldID, Village: golden.Village(), Reports: []battle_reports.Report{r}, Detail: &r}
	var out bytes.Buffer
	if err := page(d).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	return htmltest.Parse(t, out.String())
}

func infoRows(doc htmltest.Node) string {
	var lines []string
	for _, tb := range doc.ByID("attacker").All("tbody", "goods") {
		row := tb.All("th", "")[0].Text() + " " + tb.All("td", "")[0].Text()
		lines = append(lines, strings.Join(strings.Fields(row), " "))
	}
	return strings.Join(lines, "\n")
}

var (
	rome   = battle_reports.Side{PlayerName: "Rufus", VillageName: "Rome", TileID: 7, FirstUnit: support.Legionnaire}
	gaulia = battle_reports.Side{PlayerName: "Vercin", VillageName: "Gaulia", TileID: 9, FirstUnit: support.Phalanx}
)

// An attack none of whose troops came back tells the attacker nothing of
// the defence (Notice/3.tpl): "?" in every defender cell, no bounty.
func TestAFailedAttackHidesTheDefence(t *testing.T) {
	attacker, defender := rome, gaulia
	attacker.Troops, attacker.Losses = support.Troops{support.Legionnaire: 5}, support.Troops{support.Legionnaire: 5}
	defender.Troops = support.Troops{support.Phalanx: 20}
	doc := renderDetail(t, battle_reports.Report{ReportID: uuid.New(), AttackerSide: true, Attacker: attacker, Defender: defender})

	cells := doc.All("table", "defender")[0].All("td", "none")
	if len(cells) != 20 || strings.TrimSpace(cells[0].Text()) != "?" {
		t.Errorf("defender cells = %d, first %q", len(cells), cells[0].Text())
	}
	if got := infoRows(doc); got != "Information None of your soldiers returned." {
		t.Errorf("information = %q", got)
	}
}

// Rams and catapults report what they did to the wall and the buildings,
// the bounty what was carried off against what could be.
func TestSiegeInformation(t *testing.T) {
	attacker, defender := rome, gaulia
	attacker.Troops = support.Troops{support.Legionnaire: 10, support.RomanRam: 2, support.FireCatapult: 2}
	defender.Troops = support.Troops{support.Phalanx: 1}
	doc := renderDetail(t, battle_reports.Report{
		ReportID: uuid.New(), AttackerSide: true, AttackerWon: true, Attacker: attacker, Defender: defender,
		WallFrom: 3, WallDamage: 1, CatapultTargets: []int{22, 26},
		BuildingHits: []battle_reports.BuildingHit{{Slot: 22, Type: support.Granary, From: 5, To: 0}, {Slot: 26, Type: support.MainBuilding, From: 4, To: 4}},
		Loot:         support.Resources{10, 20, 30, 40}, Carry: 500,
	})
	want := strings.Join([]string{
		"Information Wall damaged from level 3 to level 2.",
		"Information Granary destroyed.",
		"Information Main Building was not damaged.",
		"Bounty 10 | 20 | 30 | 40100/500", // two divs, as the legacy writes them,
	}, "\n")
	if got := infoRows(doc); got != want {
		t.Errorf("information =\n%s\nwant\n%s", got, want)
	}
	if href, _ := doc.ByID("attacker").All("a", "")[0].Attr("href"); href != "/w/karte?d=7&c=a0" {
		t.Errorf("attacker village links to %q", href)
	}
}

// A scout report shows what the scouts found instead of a bounty.
func TestScoutInformation(t *testing.T) {
	attacker, defender := rome, gaulia
	attacker.Troops = support.Troops{support.EquitesLegati: 3}
	defender.Troops = support.Troops{support.Phalanx: 4}
	r := battle_reports.Report{ReportID: uuid.New(), Scout: true, AttackerSide: true, AttackerWon: true, ScoutsSurvived: true, Attacker: attacker, Defender: defender,
		ScoutOption: support.ScoutResources, ResourcesFound: support.Resources{1, 2, 3, 4}}
	if got := infoRows(renderDetail(t, r)); got != "Information 1 | 2 | 3 | 4Total Resources: 10" {
		t.Errorf("resources = %q", got)
	}
	r.ScoutOption, r.Defences = support.ScoutDefences, &battle_reports.Defences{ResidenceLevel: 2, WallLevel: 5, CrannyCapacity: 300}
	doc := renderDetail(t, r)
	if got := infoRows(doc); got != "Information Residence level:2 Wall level: 5 Total crannies capacity: 300" {
		t.Errorf("defences = %q", got)
	}
	if src, _ := doc.ByID("attacker").All("img", "")[11].Attr("src"); !strings.HasSuffix(src, "/g33Icon.gif") {
		t.Errorf("Gaul wall icon = %q", src)
	}
}

// Troops of other tribes stationed in the village get a table of their own.
func TestReinforcementTables(t *testing.T) {
	attacker, defender := rome, gaulia
	attacker.Troops = support.Troops{support.Legionnaire: 1}
	reinforcement := battle_reports.Side{FirstUnit: support.Clubswinger, Troops: support.Troops{support.Spearman: 6}}
	doc := renderDetail(t, battle_reports.Report{ReportID: uuid.New(), AttackerSide: true, AttackerWon: true, Attacker: attacker, Defender: defender, Reinforcements: []battle_reports.Side{reinforcement}})
	tables := doc.All("table", "defender")
	if len(tables) != 2 || !strings.Contains(tables[1].Text(), "Reinforcement") || !strings.Contains(tables[1].Text(), "6") {
		t.Fatalf("defender tables: %d", len(tables))
	}
	if img := tables[1].All("img", ""); len(img) != 10 {
		t.Errorf("reinforcement columns = %d", len(img))
	} else if c, _ := img[0].Attr("class"); c != "unit u11" {
		t.Errorf("first column %q", c)
	}
}
