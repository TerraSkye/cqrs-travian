package karte_detail

import (
	"bytes"
	"testing"

	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"
	"cqrs-travian/world"
)

// TestTileDetailMatchesPHP compares the tile details of Golden's own
// village and of the empty valley next to it (-1|1) with the ones the
// legacy PHP game serves (testdata/php/*.html, fetched by
// tools/php-reference).
func TestTileDetailMatchesPHP(t *testing.T) {
	v := golden.Village()
	for _, tt := range []struct {
		golden string
		tile   world_map.TileReadModel
		target bool
	}{
		{"own_village", world_map.TileReadModel{Coordinate: world.NewCoordinate(-1, 0), Tile: world.NewVillage(3, 3), IsVillage: true, Occupied: true,
			VillageID: v.VillageID, Village: v.Name, Owner: golden.Username, OwnerTribe: support.Roman, IsCapital: true, TileID: 20200, Size: 100}, true},
		{"empty_tile", world_map.TileReadModel{Coordinate: world.NewCoordinate(-1, 1), Tile: world.NewVillage(3, 3), IsVillage: true, TileID: 19999, Size: 100}, false},
	} {
		t.Run(tt.golden, func(t *testing.T) {
			d := pageData{WorldID: golden.WorldID, Username: golden.Username, Village: v, Tile: &tt.tile}
			if tt.target {
				d.Target = v
			}
			var out bytes.Buffer
			if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
				t.Fatal(err)
			}
			htmltest.CompareGolden(t, "testdata/php/"+tt.golden+".html", out.String())
		})
	}
}
