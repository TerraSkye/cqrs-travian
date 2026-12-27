package layout

import (
	"bytes"
	"cqrs-travian/engine/events"
	"cqrs-travian/infra/htmltest"
	"strings"
	"testing"
)

// The chrome follows the player: the Plus button and logo while the Plus
// account runs, and the gold, greyed out up to one (header.tpl, menu.tpl,
// res.tpl).
func TestChromeFollowsThePlayer(t *testing.T) {
	for _, tt := range []struct {
		chrome   Chrome
		plus     string
		logoPlus bool
		gold     string
		greyed   bool
		n5       string
	}{
		{Chrome{}, "inactive", false, "gold_g.gif", true, "i4"},
		{Chrome{Plus: true, Gold: 1}, "active", true, "gold_g.gif", true, "i4"},
		{Chrome{Gold: 25, Unread: Unread{Messages: true}}, "inactive", false, "gold.gif", false, "i2"},
	} {
		var out bytes.Buffer
		ctx := WithChrome(t.Context(), tt.chrome)
		if err := TopNav("/w").Render(ctx, &out); err != nil {
			t.Fatal(err)
		}
		if err := SideNavi("/w").Render(ctx, &out); err != nil {
			t.Fatal(err)
		}
		if err := Gold().Render(ctx, &out); err != nil {
			t.Fatal(err)
		}
		doc := htmltest.Parse(t, out.String())

		if btn := doc.ByID("btn_plus"); btn == nil || !btn.HasClass(tt.plus) {
			t.Errorf("%+v: Plus button not %s", tt.chrome, tt.plus)
		}
		if logo := doc.ByID("logo").All("img", ""); len(logo) != 1 || logo[0].HasClass("logo_plus") != tt.logoPlus {
			t.Errorf("%+v: logo_plus = %v", tt.chrome, !tt.logoPlus)
		}
		if n5 := doc.ByID("n5"); n5 == nil || !n5.HasClass(tt.n5) {
			t.Errorf("%+v: #n5 not %s", tt.chrome, tt.n5)
		}
		imgs := doc.Find(func(n htmltest.Node) bool { v, _ := n.Attr("alt"); return v == "Remaining gold" })
		if len(imgs) != 1 {
			t.Fatalf("%+v: %d gold icons", tt.chrome, len(imgs))
		}
		if src, _ := imgs[0].Attr("src"); !strings.HasSuffix(src, "/"+tt.gold) {
			t.Errorf("%+v: gold icon %s, want %s", tt.chrome, src, tt.gold)
		}
		if greyed := len(doc.All("font", "")) == 1; greyed != tt.greyed {
			t.Errorf("%+v: greyed = %v", tt.chrome, greyed)
		}
	}
}

// The direct links under the village list (links.tpl): linked while the
// Plus account runs, "buy Plus" otherwise; "*" opens a new window; a
// script target never becomes a link.
func TestDirectLinks(t *testing.T) {
	links := []events.DirectLink{
		{Pos: 1, Name: "Map", URL: "/w/karte"},
		{Pos: 2, Name: "Forum", URL: "https://forum.example/*"},
		{Pos: 3, Name: "Evil", URL: "javascript:alert(1)"},
	}
	render := func(c Chrome) htmltest.Node {
		var out bytes.Buffer
		if err := DirectLinks("/w").Render(WithChrome(t.Context(), c), &out); err != nil {
			t.Fatal(err)
		}
		return htmltest.Parse(t, out.String())
	}
	if out := render(Chrome{Plus: true}); len(out.All("table", "")) != 0 {
		t.Error("a table without links")
	}
	doc := render(Chrome{Plus: true, Links: links})
	as := doc.All("a", "")
	if len(as) != 4 {
		t.Fatalf("%d links, want the heading and 3", len(as))
	}
	if href, _ := as[0].Attr("href"); href != "/w/spieler?s=2" {
		t.Errorf("heading links %s", href)
	}
	if href, _ := as[1].Attr("href"); href != "/w/karte" {
		t.Errorf("Map links %s", href)
	}
	if href, _ := as[2].Attr("href"); href != "https://forum.example/" {
		t.Errorf("Forum links %s", href)
	}
	if target, _ := as[2].Attr("target"); target != "_blank" || len(as[2].All("img", "")) != 1 {
		t.Error("the external link does not open a new window with its icon")
	}
	if href, _ := as[3].Attr("href"); strings.HasPrefix(href, "javascript") {
		t.Errorf("script link kept: %s", href)
	}
	doc = render(Chrome{Links: links})
	if as := doc.All("a", ""); len(as) != 1 {
		t.Errorf("without Plus: %d links, want only the heading", len(as))
	}
	if n := strings.Count(doc.Text(), "buy Plus"); n != 3 {
		t.Errorf("without Plus: %d \"buy Plus\", want 3", n)
	}
}
