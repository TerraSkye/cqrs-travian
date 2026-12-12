package a2b

import (
	"bytes"
	"cqrs-travian/engine/economy"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra/htmltest"
	"cqrs-travian/world"
	"strconv"
	"testing"
)

func fixtureVillage() *village_overview.Village {
	v := &village_overview.Village{Name: "Rome", Village: economy.Village{Tribe: support.Roman, Speed: 1, Troops: support.Troops{support.Legionnaire: 10, support.EquitesLegati: 2, support.FireCatapult: 25}}, Coordinate: world.NewCoordinate(0, 0)}
	v.Slots[39] = village_overview.Slot{Type: support.RallyPoint, Level: 20}
	return v
}

func render(t *testing.T, d pageData) htmltest.Node {
	t.Helper()
	var out bytes.Buffer
	if err := page(d).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	doc := htmltest.Parse(t, out.String())
	htmltest.CheckLinks(t, doc)
	if forms := doc.All("form", ""); len(forms) != 1 {
		t.Errorf("%d forms, want 1", len(forms))
	}
	return doc
}

// The form (units_1.tpl, search.tpl) for an oasis reached from the map:
// the grid's ten inputs, disabled for units not at home, the "(n)" links
// filling them; the mission radios with the raid preselected and the
// others disabled; the coordinates prefilled.
func TestFormStructureForAnOasis(t *testing.T) {
	doc := render(t, pageData{WorldID: "w", Village: fixtureVillage(), Mission: missionRaid, OasisOnly: true, X: "3", Y: "-4"})
	troops := doc.ByID("troops")
	if troops == nil {
		t.Fatal("no #troops")
	}
	inputs := troops.Inputs()
	for i := 1; i <= 10; i++ {
		in, ok := inputs["t"+strconv.Itoa(i)]
		if !ok {
			t.Errorf("no input t%d", i)
			continue
		}
		_, disabled := in.Attr("disabled")
		athome := i == 1 || i == 4 || i == 8 // Legionnaire, Equites Legati, Fire Catapult
		if disabled == athome {
			t.Errorf("t%d disabled=%v, at home=%v", i, disabled, athome)
		}
	}
	if links := troops.All("a", ""); len(links) != 3 {
		t.Errorf("%d fill links, want 3", len(links))
	} else if onclick, _ := links[0].Attr("onclick"); onclick == "" {
		t.Errorf("the fill link has no onclick")
	}
	if rows := troops.All("tr", ""); len(rows) != 3 || len(rows[0].Children("td")) != 4 {
		t.Errorf("grid is %d rows", len(rows))
	}
	coords := doc.ByID("coords")
	if coords == nil {
		t.Fatal("no #coords")
	}
	radios := map[string]htmltest.Node{}
	for _, in := range coords.All("input", "radio") {
		if name, _ := in.Attr("name"); name == "c" {
			v, _ := in.Attr("value")
			radios[v] = in
		}
	}
	if len(radios) != 3 {
		t.Fatalf("mission radios = %d", len(radios))
	}
	if _, d := radios["2"].Attr("disabled"); !d {
		t.Errorf("reinforcement not disabled for an oasis")
	}
	if _, d := radios["3"].Attr("disabled"); !d {
		t.Errorf("normal attack not disabled for an oasis")
	}
	if _, c := radios["4"].Attr("checked"); !c {
		t.Errorf("raid not preselected")
	}
	if _, c := radios["2"].Attr("checked"); c {
		t.Errorf("reinforcement checked too")
	}
	ins := coords.Inputs()
	if x, _ := ins["x"].Attr("value"); x != "3" {
		t.Errorf("x = %q", x)
	}
	if y, _ := ins["y"].Attr("value"); y != "-4" {
		t.Errorf("y = %q", y)
	}
	if _, ok := ins["dname"]; !ok {
		t.Errorf("no village name box")
	}
	if doc.ByID("btn_ok") == nil {
		t.Errorf("no ok button")
	}
}

// The default form preselects the reinforcement and disables nothing.
func TestFormDefaults(t *testing.T) {
	doc := render(t, pageData{WorldID: "w", Village: fixtureVillage(), Mission: missionReinforce})
	for _, in := range doc.ByID("coords").All("input", "radio") {
		v, _ := in.Attr("value")
		_, disabled := in.Attr("disabled")
		_, checked := in.Attr("checked")
		if disabled || checked != (v == "2") {
			t.Errorf("radio c=%s disabled=%v checked=%v", v, disabled, checked)
		}
	}
}

// The confirmation (attack.tpl): the destination, the troop table, the
// options of the mission, the arrival, and the hidden fields that carry
// the party to the send.
func TestConfirmationStructure(t *testing.T) {
	v := fixtureVillage()
	tile := &world_map.TileReadModel{Coordinate: world.NewCoordinate(3, -4), Tile: world.NewVillage(3, 1), IsVillage: true, Occupied: true, Village: "Carthage", Owner: "hannibal", TileID: 77, Size: 13}
	counts := [11]int64{0, 4, 0, 0, 0, 0, 0, 0, 25}
	troops := support.Troops{support.Legionnaire: 4, support.FireCatapult: 25}
	doc := render(t, pageData{WorldID: "w", Village: v, Confirm: confirmOf(v, tile, missionAttack, counts, troops)})
	if h := doc.All("h1", ""); len(h) != 1 || h[0].Text() != "Normal attack to Carthage" {
		t.Errorf("heading %v", h)
	}
	info := doc.ByID("short_info")
	if info == nil || len(info.All("a", "")) != 1 {
		t.Fatalf("short_info")
	}
	if href, _ := info.All("a", "")[0].Attr("href"); href != "/w/karte?d=77&c=a0" {
		t.Errorf("destination link %q", href)
	}
	tables := doc.All("table", "troop_details")
	if len(tables) != 1 {
		t.Fatalf("%d troop tables", len(tables))
	}
	table := tables[0]
	if len(table.Children("thead")) != 1 || len(table.All("tbody", "units")) != 1 || len(table.All("tbody", "infos")) != 1 {
		t.Errorf("table parts")
	}
	if cells := table.All("tbody", "units")[0].Children("tr")[1].Children("td"); len(cells) != 10 || cells[0].Text() != "4" || cells[7].Text() != "25" || !cells[1].HasClass("none") {
		t.Errorf("counts row %d cells", len(cells))
	}
	cata := table.All("tbody", "cata")
	if len(cata) != 1 || len(cata[0].All("select", "")) != 2 {
		t.Errorf("catapult rows: Rally Point 20 with 25 catapults offers two targets")
	}
	if len(table.All("tbody", "options")) != 0 {
		t.Errorf("scouting options on an attack")
	}
	ins := doc.All("form", "")[0].Inputs()
	for _, name := range []string{"t1", "t5", "t10", "x", "y", "c", "a", "ckey"} {
		in, ok := ins[name]
		if !ok {
			t.Errorf("no hidden %s", name)
			continue
		}
		if typ, _ := in.Attr("type"); typ != "hidden" {
			t.Errorf("%s is %s", name, typ)
		}
	}
	if v, _ := ins["t8"].Attr("value"); v != "25" {
		t.Errorf("t8 = %q", v)
	}
	if v, _ := ins["c"].Attr("value"); v != "3" {
		t.Errorf("c = %q", v)
	}
	if doc.ByID("btn_ok") == nil {
		t.Errorf("no ok button")
	}

	// Scouts only: the scouting options; a raid with catapults: the warning.
	doc = render(t, pageData{WorldID: "w", Village: v, Confirm: confirmOf(v, tile, missionScout, [11]int64{0, 0, 0, 0, 2}, support.Troops{support.EquitesLegati: 2})})
	if opts := doc.All("tbody", "options"); len(opts) != 1 || len(opts[0].All("input", "radio")) != 2 {
		t.Errorf("scouting options")
	}
	doc = render(t, pageData{WorldID: "w", Village: v, Confirm: confirmOf(v, tile, missionRaid, counts, troops)})
	if len(doc.All("tbody", "cata")) != 0 || len(doc.All("tbody", "infos")) != 2 {
		t.Errorf("a raid with catapults warns instead of aiming")
	}
}
