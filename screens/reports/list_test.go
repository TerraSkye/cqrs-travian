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
