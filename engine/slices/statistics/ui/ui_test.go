package ui

import (
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/statistics"
	"cqrs-travian/engine/support"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestPlayerRankingMarkup(t *testing.T) {
	me, other := uuid.New(), uuid.New()
	rm := &statistics.PageReadModel{
		Rows: []statistics.Row{
			{Rank: 21, Player: statistics.Player{PlayerID: other, Name: "big", Tribe: support.Roman, Villages: 3, Population: 900}},
			{Rank: 22, Player: statistics.Player{PlayerID: me, Name: "me", Tribe: support.Gual, Villages: 1, Population: 100, AttackPoints: 7}},
		},
		Start: 21, Total: 45, Highlight: 22,
	}
	var out strings.Builder
	if err := PlayerRanking("/w1", TabPlayers, rm).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		`<table cellpadding="1" cellspacing="1" id="player">`,
		`The largest players`,
		`<div id="submenu2">`,
		`<tr><td class="ra">21.</td><td class="pla"><a href="/w1/spieler?uid=` + other.String() + `">big</a></td><td class="al">-</td> <td class="pop">900</td><td class="vil">3</td></tr>`,
		`<tr class="hl"><td class="ra fc">22.</td><td class="pla"><a href="/w1/spieler?uid=` + me.String() + `">me</a></td>`,
		`<a href="/w1/statistiken?id=1&amp;rank=1">&laquo; back</a>`,
		`<a href="/w1/statistiken?id=1&amp;rank=41">forward &raquo;</a>`,
		`name="rank" value="22"`,
		`<input type="hidden" name="ft" value="r1">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in\n%s", want, html)
		}
	}

	out.Reset()
	rm.NotFound, rm.Highlight = "ghost", 0
	if err := PlayerRanking("/w1", TabAttackers, rm).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html = out.String()
	for _, want := range []string{
		`id="player_off" class="row_table_data"`,
		`The most successful attackers`,
		`The user <b>"ghost"</b> does not exist.`,
		`<td class="pop">100</td><td class="vil">1</td><td class="po">7</td>`,
		`class="btn_off active"`,
		`name="rank" value="21"`,
		`name="name" value="ghost"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in\n%s", want, html)
		}
	}
	if strings.Contains(html, `class="hl"`) || strings.Contains(html, "submenu2") {
		t.Errorf("attack tab: no highlight and no tribe buttons expected in\n%s", html)
	}
}

func TestTop10Markup(t *testing.T) {
	me := uuid.New()
	rm := &statistics.Top10ReadModel{
		Attackers:     []statistics.Row{{Rank: 1, Player: statistics.Player{PlayerID: uuid.New(), Name: "top", AttackPoints: 50}}},
		ViewerAttack:  &statistics.Row{Rank: 0, Player: statistics.Player{PlayerID: me, Name: "me", AttackPoints: 2}},
		Defenders:     []statistics.Row{{Rank: 1, Player: statistics.Player{PlayerID: me, Name: "me", DefencePoints: 9}}},
		ViewerDefence: &statistics.Row{Rank: 1, Player: statistics.Player{PlayerID: me, Name: "me", DefencePoints: 9}},
	}
	var out strings.Builder
	if err := Top10("/w1", rm).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		`id="top10_offs" class="top10 row_table_data"`,
		`<tr><td class="ra fc">1.&nbsp;</td><td class="pla"><a href="/w1/spieler?uid=`,
		`<tr><td colspan="3" class="empty"></td></tr>`,
		`<tr class="none"><td class="ra fc">?&nbsp;</td><td class="pla">me</td><td class="val lc">2</td></tr>`,
		`<tr class="own hl"><td class="ra fc">1.&nbsp;</td>`,
		`<tr class="none"><td class="ra fc">1&nbsp;</td><td class="pla">me</td><td class="val lc">9</td></tr>`,
		`id="top10_climbers"`,
		`id="top10_raiders"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in\n%s", want, html)
		}
	}
}

func TestEmptyTabsAndGeneral(t *testing.T) {
	var out strings.Builder
	if err := Alliances("/w1", TabAlliances, nil).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `<td class="none" colspan="5">No alliances found</td>`) {
		t.Errorf("alliances:\n%s", out.String())
	}
	out.Reset()
	id := uuid.New()
	if err := Alliances("/w1", TabAlliances, []alliances.Summary{{AllianceID: id, Tag: "T&G", Name: "Tag", Members: 2, Points: 300, Average: 150, Rank: 1}}).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`/w1/allianz?aid=` + id.String(), `>T&amp;G</a>`, `<td class="po">300</td>`, `<td class="ra">1.</td>`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("alliance list: missing %q in\n%s", want, out.String())
		}
	}
	out.Reset()
	if err := General(&statistics.GeneralReadModel{Players: 3, Romans: 2, Gauls: 1}).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `<tr><td>Romans</td><td>2</td><td>66.67%</td></tr>`) || !strings.Contains(out.String(), `<td>Teutons</td><td>0</td><td>0%</td>`) {
		t.Errorf("general:\n%s", out.String())
	}
}
