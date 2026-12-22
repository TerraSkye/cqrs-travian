package layout

import (
	"bytes"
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
