package karte

import (
	"context"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"encoding/json"
	"fmt"
	"math"

	"github.com/go-kit/kit/endpoint"
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// karteDataByCoordinateRequest mirrors the legacy ajax.php?f=k7 map-scroll
// request (see Templates/Ajax/mapscroll.tpl): (x,y) is the currently
// centered tile, (xx,yy) is the tile being scrolled toward, and the new
// view centers on their midpoint. The endpoint always returns a fixed 7x7
// grid ("k7" is a literal legacy switch-case value, not a variable zoom).
type karteDataByCoordinateRequest struct {
	worldID uuid.UUID
	x       int
	y       int
	xx      int
	yy      int
}

func makeGetKaretByCoordinate(bus *cqrs.QueryBus) endpoint.Endpoint {

	getWorld := cqrs.NewQueryGateway[world_map.Query, *world_map.ReadModel](bus)
	getCluster := cqrs.NewQueryGateway[world_map.ClusterQuery, *world_map.ClusterReadModel](bus)

	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(karteDataByCoordinateRequest)

		world, err := getWorld(ctx, world_map.Query{WorldId: req.worldID})

		if err != nil {
			// world not found
			return nil, err
		}

		clusterSize := int(math.Abs(float64(req.x)-float64(req.xx))) + 1

		//const clusterSize = 7

		centerTile, err := world.Data.GetCoordinate((req.x+req.xx)/2, (req.y+req.yy)/2)

		if err != nil {
			return nil, err
		}

		cluster, err := getCluster(ctx, world_map.ClusterQuery{
			WorldID: req.worldID,
			X:       centerTile.X(),
			Y:       centerTile.Y(),
			Zoom:    clusterSize,
		})

		if err != nil {
			return nil, err
		}

		tiles := make([][]Tile, len(cluster.Rows))

		for i, row := range cluster.Rows {
			tiles[i] = make([]Tile, len(row))

			for j, cell := range row {
				coordinate, _ := world.Data.GetCoordinate(cell.X, cell.Y)
				tiles[i][j] = tileFromCell(world.Data.Id(coordinate), cell)
			}

		}
		//TODO
		return karteResponse{
			WorldId:  req.worldID.String(),
			HalfAxis: world.Data.HalfAxis(),
			Tiles:    tiles,
		}, nil
	}
}

type karteDataRequest struct {
	worldID uuid.UUID
	tileID  int
	zoom    int
}

func makeGerKarteByTileId(bus *cqrs.QueryBus) endpoint.Endpoint {

	getWorld := cqrs.NewQueryGateway[world_map.Query, *world_map.ReadModel](bus)
	getCluster := cqrs.NewQueryGateway[world_map.ClusterQuery, *world_map.ClusterReadModel](bus)

	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(karteDataRequest)

		world, err := getWorld(ctx, world_map.Query{WorldId: req.worldID})

		if err != nil {
			// world not found
			return nil, err
		}

		coordinate, err := world.Data.GetCoordinateById(req.tileID)

		if err != nil {
			return nil, err
		}

		if err != nil {
			return nil, err
		}

		cluster, err := getCluster(ctx, world_map.ClusterQuery{
			WorldID: req.worldID,
			X:       coordinate.X(),
			Y:       coordinate.Y(),
			Zoom:    req.zoom,
		})

		if err != nil {
			return nil, err
		}

		tiles := make([][]Tile, len(cluster.Rows))

		for i, row := range cluster.Rows {
			tiles[i] = make([]Tile, len(row))

			for j, cell := range row {
				cellCoordinate, _ := world.Data.GetCoordinate(cell.X, cell.Y)
				tiles[i][j] = tileFromCell(world.Data.Id(cellCoordinate), cell)
			}
		}

		return karteResponse{
			ID:       req.tileID,
			X:        coordinate.X(),
			Y:        coordinate.Y(),
			North:    world.Data.Id(world.Data.Relative(coordinate, 0, 1)),
			South:    world.Data.Id(world.Data.Relative(coordinate, 0, -1)),
			East:     world.Data.Id(world.Data.Relative(coordinate, 1, 0)),
			West:     world.Data.Id(world.Data.Relative(coordinate, -1, 0)),
			FarNorth: world.Data.Id(world.Data.Relative(coordinate, 0, req.zoom)),
			FarSouth: world.Data.Id(world.Data.Relative(coordinate, 0, -req.zoom)),
			FarEast:  world.Data.Id(world.Data.Relative(coordinate, req.zoom, 0)),
			FarWest:  world.Data.Id(world.Data.Relative(coordinate, -req.zoom, 0)),
			Username: "",
			WorldId:  req.worldID.String(),
			HalfAxis: world.Data.HalfAxis(),
			Tiles:    tiles,
		}, nil
	}
}

type karteResponse struct {
	// current coordinates
	ID int
	X  int
	Y  int

	// navigation tiles
	North int
	South int
	East  int
	West  int
	// chunk navigation
	FarNorth int
	FarSouth int
	FarEast  int
	FarWest  int

	Username string
	WorldId  string
	HalfAxis int
	Tiles    [][]Tile
}

type karteDefaultRequest struct {
	worldID uuid.UUID
	zoom    int
}

func makeGetKarteByActiveVillageID(bus *cqrs.QueryBus) endpoint.Endpoint {

	getWorld := cqrs.NewQueryGateway[world_map.Query, *world_map.ReadModel](bus)
	getCluster := cqrs.NewQueryGateway[world_map.ClusterQuery, *world_map.ClusterReadModel](bus)
	getActiveVillage := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](bus)

	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(karteDefaultRequest)

		world, err := getWorld(ctx, world_map.Query{WorldId: req.worldID})

		if err != nil {
			// world not found
			return nil, err
		}

		village, err := getActiveVillage(ctx, active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(ctx)})

		if err != nil {
			// world not found
			return nil, err
		}

		if err != nil {
			// world not found
			return nil, err
		}

		cluster, err := getCluster(ctx, world_map.ClusterQuery{
			WorldID: req.worldID,
			X:       village.Coordinate.X(),
			Y:       village.Coordinate.Y(),
			Zoom:    req.zoom,
		})
		_ = cluster
		if err != nil {
			return nil, err
		}

		tiles := make([][]Tile, len(cluster.Rows))

		for i, row := range cluster.Rows {
			tiles[i] = make([]Tile, len(row))

			for j, cell := range row {
				coordinate, _ := world.Data.GetCoordinate(cell.X, cell.Y)
				tiles[i][j] = tileFromCell(world.Data.Id(coordinate), cell)
			}

		}

		return karteResponse{
			ID:       world.Data.Id(village.Coordinate),
			X:        village.Coordinate.X(),
			Y:        village.Coordinate.Y(),
			North:    world.Data.Id(world.Data.Relative(village.Coordinate, 0, 1)),
			South:    world.Data.Id(world.Data.Relative(village.Coordinate, 0, -1)),
			East:     world.Data.Id(world.Data.Relative(village.Coordinate, 1, 0)),
			West:     world.Data.Id(world.Data.Relative(village.Coordinate, -1, 0)),
			FarNorth: world.Data.Id(world.Data.Relative(village.Coordinate, 0, req.zoom)),
			FarSouth: world.Data.Id(world.Data.Relative(village.Coordinate, 0, -req.zoom)),
			FarEast:  world.Data.Id(world.Data.Relative(village.Coordinate, req.zoom, 0)),
			FarWest:  world.Data.Id(world.Data.Relative(village.Coordinate, -req.zoom, 0)),
			Username: "",
			WorldId:  req.worldID.String(),
			HalfAxis: world.Data.HalfAxis(),
			Tiles:    tiles,
		}, nil
	}
}

type Chunk [][]Tile

type Tile struct {
	X        int
	Y        int
	Id       int
	Nr       int // resource/oasis layout number shown in the empty-tile hover popup (unx.js te()'s "nr")
	TileType int // 0 = normal field/village, else the oasis layout number (1-12) ("typ" in unx.js te())
	Img      string
	Dname    string
	Name     string
	Ew       string
	Ally     string
	Vid      int
}

// MarshalJSON encodes a Tile as the legacy client's positional tuple format
// consumed by unx.js's te(): [x, y, nr, typ, "z=<id>&c=<check>", img, dname],
// with [name, ew, ally, vid] appended when the tile has a village or a
// conquered oasis (see Templates/Map/mapview.tpl's $map_js). Deliberately
// omits trailing atyp/atime elements: unx.js's gh() only shows (and
// auto-reloads on) an attack countdown when area.details.atime is not
// undefined, and no troop-movement data exists in this domain yet — sending
// atime as "" would set it to a defined-but-empty value instead of leaving
// it genuinely absent, making gh() treat every village as under attack.
func (t Tile) MarshalJSON() ([]byte, error) {
	values := []interface{}{
		t.X,
		t.Y,
		t.Nr,
		t.TileType,
		fmt.Sprintf("d=%d&c=a0", t.Id),
		t.Img,
		t.Dname,
	}

	if t.Name != "" {
		values = append(values, t.Name, t.Ew, t.Ally, t.Vid)
	}

	return json.Marshal(values)
}

// oasisTileType returns the tile's oasis layout number (1-12), or 0 if the
// tile is a normal field/village.
func oasisTileType(cell world_map.MapTile) int {
	if !cell.IsOasis {
		return 0
	}
	return int(cell.LayoutID)
}

// tileClass returns the CSS class that renders this tile's sprite in
// #map_content (see assets/gpack/travian_default/lang/en/compact.css):
// occupied villages use "b<relation><pop-tier>" (b00-b35, own/tier-0 as a
// placeholder here since alliance-relation and population data don't exist
// in this domain yet), oases use "o<layout>" (o0-o12), and empty normal
// fields use "t<displayLayout>" (t0-t9).
func tileClass(cell world_map.MapTile) string {
	switch {
	case cell.HasVillage:
		return "b00"
	case cell.IsOasis:
		return fmt.Sprintf("o%d", cell.LayoutID)
	default:
		return fmt.Sprintf("t%d", cell.DisplayLayout)
	}
}

// tileFromCell builds a Tile from a resolved coordinate and its enriched
// world_map.MapTile, wiring in whatever village data is available.
func tileFromCell(id int, cell world_map.MapTile) Tile {
	t := Tile{
		X:        cell.X,
		Y:        cell.Y,
		Id:       id,
		Nr:       int(cell.DisplayLayout),
		TileType: oasisTileType(cell),
		Img:      tileClass(cell),
	}

	if cell.HasVillage {
		t.Dname = cell.VillageName
		t.Name = cell.OwnerUsername
		t.Ew = "-"
		t.Vid = tribeVid(cell.OwnerTribe)
	}

	return t
}

// tribeVid maps a Tribe to the numeric id unx.js's $e() uses for the
// "tribe<N>" CSS class on the hover infobox's village name (see
// span.tribe1/2/3 in compact.css), matching the legacy Roman/Teuton/Gaul
// numbering also used for troop type ids (see support/research.go).
func tribeVid(t support.Tribe) int {
	switch t {
	case support.Roman:
		return 1
	case support.Teutons:
		return 2
	case support.Gual:
		return 3
	default:
		return 0
	}
}
