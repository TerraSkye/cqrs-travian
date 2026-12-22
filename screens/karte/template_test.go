package karte

import (
	"context"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra/htmltest"
	"strings"
	"testing"
)

// fixture is a 7x7 map around (0|0) seen by a player with a village.
func fixture() karteResponse {
	d := karteResponse{ID: 24, X: 0, Y: 0, North: 17, South: 31, East: 25, West: 23, FarNorth: 3, FarSouth: 45, FarEast: 27, FarWest: 21,
		Username: "smoker", WorldId: "w1", HalfAxis: 200}
	d.Village = &village_overview.Village{Name: "smoker's village"}
	d.Village.Exists = true
	d.Village.Tribe = support.Roman
	d.Village.Speed = 1
	d.Village.Balance = support.Resources{750, 750, 750, 750}
	d.Village.Resources = d.Village.Balance
	d.Tiles = make([][]Tile, 7)
	for i := range d.Tiles {
		d.Tiles[i] = make([]Tile, 7)
		for j := range d.Tiles[i] {
			d.Tiles[i][j] = Tile{X: i - 3, Y: j - 3, Id: i*7 + j + 1, Img: "t3"} // column i, row j from the south-west
		}
	}
	d.Tiles[3][3] = Tile{X: 0, Y: 0, Id: 24, Img: "b00", Dname: "smoker's village", Name: "smoker", Ew: "-", Vid: 1}
	return d
}

// TestPageHasTheSharedChrome checks the map page carries the same header,
// side navigation, resource bar and server time as dorf1/dorf2, around the
// legacy map markup unx.js drives.
func TestPageHasTheSharedChrome(t *testing.T) {
	var sb strings.Builder
	if err := page(fixture()).Render(context.Background(), &sb); err != nil {
		t.Fatal(err)
	}
	doc := htmltest.Parse(t, sb.String())
	for _, id := range []string{"header", "mtop", "n1", "n2", "n3", "n4", "n5", "plus", "side_navi", "res", "stime", "map", "map_content", "map_rulers", "map_overlay", "map_coords", "map_infobox"} {
		if doc.ByID(id) == nil {
			t.Errorf("#%s missing", id)
		}
	}
	// menu.tpl's links: the homepage, the world's forum and Plus.
	if got := doc.ByID("side_navi").Text(); !strings.Contains(got, "Homepage") || !strings.Contains(got, "Forum") {
		t.Errorf("side navigation shows %q, want menu.tpl's links", got)
	}
	if got := doc.ByID("l4").Text(); got != "750/800" {
		t.Errorf("resource bar lumber = %q, want 750/800", got)
	}
	if areas := doc.ByID("map_overlay").Children("area"); len(areas) != 49+4 {
		t.Errorf("map overlay has %d areas, want 49 tiles + 4 arrows", len(areas))
	}
	if tiles := doc.ByID("map_content").Children("div"); len(tiles) != 49 {
		t.Errorf("map content has %d tiles, want 49", len(tiles))
	}
	if href, _ := doc.ByID("a_3_3").Attr("href"); href != "/w1/karte?d=24&c=a0" {
		t.Errorf("centre tile links to %q", href)
	}
	if href, _ := doc.ByID("ma_n1p7").Attr("href"); href != "/w1/karte?z=3&c=a0" {
		t.Errorf("far north links to %q", href)
	}
	if !strings.Contains(sb.String(), `m_c.ad = [[[-3,-3,0,0,"d=1\u0026c=a0","t3",""]`) {
		t.Error("map script does not carry the tile tuples for unx.js")
	}
	// map_init reads the infobox by firstChild/nextSibling: a whitespace
	// node between its parts stops the map's script before the tiles get
	// their details, and every scroll then fails.
	if !strings.Contains(sb.String(), `class="default"><thead><tr><th colspan="2">Details</th></tr></thead><tbody><tr><th>Player</th><td>-</td></tr><tr><th>Population</th>`) {
		t.Error("the infobox has whitespace between its nodes")
	}
	if !strings.Contains(sb.String(), `"n1": 17`) {
		t.Error("map script does not carry the navigation ids")
	}
	htmltest.CheckLinks(t, doc)
}
