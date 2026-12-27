package reports

import (
	"bytes"
	"testing"

	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"
	"cqrs-travian/screens/layout"

	"github.com/google/uuid"
)

// TestReportsMatchPHP compares Golden's empty report list with the one the
// legacy PHP game serves (testdata/php/reports.html, fetched by
// tools/php-reference).
func TestReportsMatchPHP(t *testing.T) {
	d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: golden.Village()}
	var out bytes.Buffer
	if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/reports.html", out.String())
}

// TestUnreadReportMatchesPHP compares the list holding one unopened report
// with PHP's after `php-reference state report` (testdata/php/
// reports_unread.html): Golden's Legionnaires raided the nearest oasis and
// won with losses. The report is "(new)", and the header lights reports
// (with the unread welcome message: i1).
func TestUnreadReportMatchesPHP(t *testing.T) {
	v := golden.Village()
	raid := battle_reports.Report{
		ReportID: uuid.New(), Raid: true, AttackerSide: true, AttackerWon: true, Tick: v.CurrentTick,
		Attacker: battle_reports.Side{VillageName: "Golden's village", Troops: support.Troops{support.Legionnaire: 10}, Losses: support.Troops{support.Legionnaire: 1}},
		Defender: battle_reports.Side{VillageName: battle_reports.OasisName},
	}
	d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: v, Reports: []battle_reports.Report{raid}}
	ctx := layout.WithChrome(t.Context(), layout.Chrome{Unread: layout.Unread{Messages: true, Reports: true}, Hour: golden.Noon()})
	var out bytes.Buffer
	if err := page(d).Render(ctx, &out); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/reports_unread.html", out.String())
}

// TestRaidReportMatchesPHP compares the opened raid report with PHP's
// (testdata/php/report_raid.html, berichte.php?id=1 in the same state).
// Reading it put the header's reports out; the welcome message is still
// unread (i2).
func TestRaidReportMatchesPHP(t *testing.T) {
	v := golden.Village()
	raid := battle_reports.Report{
		ReportID: uuid.New(), Raid: true, AttackerSide: true, AttackerWon: true, Tick: v.CurrentTick, Read: true,
		Attacker: battle_reports.Side{PlayerName: golden.Username, VillageName: "Golden's village", TileID: 20200, FirstUnit: support.Legionnaire, Troops: support.Troops{support.Legionnaire: 10}, Losses: support.Troops{support.Legionnaire: 7}},
		Defender: battle_reports.Side{PlayerName: battle_reports.NatureName, VillageName: battle_reports.OasisName, TileID: 20605, FirstUnit: support.Rat, Troops: support.Troops{support.WildBoar: 2, support.Bear: 1}, Losses: support.Troops{support.WildBoar: 2, support.Bear: 1}},
		Loot:     support.Resources{0, 0, 0, 0}, Carry: 150,
	}
	d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: v, Reports: []battle_reports.Report{raid}, Detail: &raid}
	var out bytes.Buffer
	if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/report_raid.html", out.String())
}

// TestPlusReportsMatchPHP compares the list with a running Plus account
// with PHP's after `state plus` and `state report`: the unread raid with
// the select-all box and the archive button (reports_plus.html), and the
// empty archive (t=5, reports_archive.html).
func TestPlusReportsMatchPHP(t *testing.T) {
	v := golden.Village()
	raid := battle_reports.Report{
		ReportID: uuid.New(), Raid: true, AttackerSide: true, AttackerWon: true, Tick: v.CurrentTick,
		Attacker: battle_reports.Side{VillageName: "Golden's village", Troops: support.Troops{support.Legionnaire: 10}, Losses: support.Troops{support.Legionnaire: 1}},
		Defender: battle_reports.Side{VillageName: battle_reports.OasisName},
	}
	ctx := layout.WithChrome(t.Context(), layout.Chrome{Unread: layout.Unread{Messages: true, Reports: true}, Plus: true, PlayerID: golden.PlayerID, Hour: golden.Noon()})
	for name, tab := range map[string]string{"reports_plus": "", "reports_archive": "5"} {
		t.Run(name, func(t *testing.T) {
			d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: v, Reports: []battle_reports.Report{raid}, Plus: true, Tab: tab}
			var out bytes.Buffer
			if err := page(d).Render(ctx, &out); err != nil {
				t.Fatal(err)
			}
			htmltest.CompareGolden(t, "testdata/php/"+name+".html", out.String())
		})
	}
}
