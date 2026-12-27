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

// The list shows each report with the icon of its legacy kind, and a
// category shows only its kinds: attacks the battles, miscellaneous the
// scouting.
func TestReportListByCategory(t *testing.T) {
	won := battle_reports.Report{ReportID: uuid.New(), AttackerSide: true, AttackerWon: true, Attacker: battle_reports.Side{VillageName: "A"}, Defender: battle_reports.Side{VillageName: "B"}}
	defended := battle_reports.Report{ReportID: uuid.New(), Defender: battle_reports.Side{VillageName: "C", Losses: support.Troops{support.Phalanx: 1}}, Attacker: battle_reports.Side{VillageName: "D"}}
	scouted := battle_reports.Report{ReportID: uuid.New(), Scout: true, AttackerSide: true, Attacker: battle_reports.Side{VillageName: "E"}, Defender: battle_reports.Side{VillageName: "F"}}
	all := []battle_reports.Report{won, defended, scouted}

	for _, tt := range []struct {
		tab  string
		want []string // the icons, in order
	}{
		{"", []string{"iReport1", "iReport5", "scouts/19.gif"}},
		{"3", []string{"iReport1", "iReport5"}},
		{"4", []string{"scouts/19.gif"}},
		{"2", nil},
	} {
		d := pageData{WorldID: golden.WorldID, Village: golden.Village(), Reports: all, Tab: tt.tab}
		var out bytes.Buffer
		if err := page(d).Render(t.Context(), &out); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, img := range htmltest.Parse(t, out.String()).ByID("overview").All("img", "") {
			src, _ := img.Attr("src")
			class, _ := img.Attr("class")
			if i := strings.Index(src, "scouts/"); i >= 0 {
				got = append(got, src[i:])
			} else {
				got = append(got, strings.Fields(class)[1])
			}
		}
		if strings.Join(got, " ") != strings.Join(tt.want, " ") {
			t.Errorf("tab %q shows %v, want %v", tt.tab, got, tt.want)
		}
	}
}

// With Plus the archive tab lists only the archived reports, with the
// back button; the other tabs leave them out and offer the archive
// button. Without Plus neither button nor tab shows.
func TestReportArchive(t *testing.T) {
	kept := battle_reports.Report{ReportID: uuid.New(), AttackerSide: true, AttackerWon: true, Attacker: battle_reports.Side{VillageName: "A"}, Defender: battle_reports.Side{VillageName: "B"}}
	archived := kept
	archived.ReportID, archived.Archived = uuid.New(), true
	render := func(d pageData) htmltest.Node {
		d.WorldID, d.Village, d.Reports = golden.WorldID, golden.Village(), []battle_reports.Report{kept, archived}
		var out bytes.Buffer
		if err := page(d).Render(t.Context(), &out); err != nil {
			t.Fatal(err)
		}
		return htmltest.Parse(t, out.String())
	}
	rows := func(doc htmltest.Node) int { return len(doc.ByID("overview").All("input", "check")) }

	doc := render(pageData{Plus: true})
	if n := rows(doc); n != 2 { // the report and the select-all box
		t.Errorf("all: %d boxes, want the kept report and select-all", n)
	}
	if doc.ByID("btn_archiv") == nil || doc.ByID("btn_back") != nil || !strings.Contains(doc.ByID("textmenu").Text(), "Archive") {
		t.Error("all with Plus: want the archive button and tab")
	}
	doc = render(pageData{Plus: true, Tab: "5"})
	if boxes := doc.ByID("overview").All("input", "check"); len(boxes) != 2 {
		t.Errorf("archive: %d boxes", len(boxes))
	} else if v, _ := boxes[1].Attr("value"); v != archived.ReportID.String() {
		t.Errorf("archive lists %s", v)
	}
	if doc.ByID("btn_back") == nil || doc.ByID("btn_archiv") != nil {
		t.Error("archive: want the back button")
	}
	doc = render(pageData{})
	if doc.ByID("btn_archiv") != nil || doc.ByID("s10") != nil || strings.Contains(doc.ByID("textmenu").Text(), "Archive") {
		t.Error("without Plus: archive controls shown")
	}
}
