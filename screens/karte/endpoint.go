package karte

import (
	"context"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/world"
	"encoding/json"
	"errors"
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

		tiles := grid(world.Data, cluster.Rows)
		//TODO
		return karteResponse{
			WorldId:  req.worldID.String(),
			HalfAxis: world.Data.HalfAxis(),
			Tiles:    tiles,
		}, nil
	}
}

// grid lays the cluster out as the legacy client indexes it: tiles[i][j]
// is the tile i columns east and j rows north of the south-west corner
// (m_c.ad[i][j], the a_i_j/i_i_j areas, xg()'s ng[i][j]), as mapview.tpl
// and mapscroll.tpl listed them: x outer, y ascending inner. The cluster
// comes as rows, the northernmost first.
func grid(w *world.World, rows [][]world_map.MapTile) [][]Tile {
	n := len(rows)
	tiles := make([][]Tile, n)
	for i := range tiles {
		tiles[i] = make([]Tile, n)
		for j := range tiles[i] {
			cell := rows[n-1-j][i]
			coordinate, _ := w.GetCoordinate(cell.X, cell.Y)
			tiles[i][j] = tileFromCell(w.Id(coordinate), cell)
		}
	}
	return tiles
}

// viewer is who looks at the map: the session's player and their active
// village, for the side navigation and the resource bar. Both stay empty
// for a session without a village.
type viewer struct {
	Username string
	Village  *village_overview.Village
}

// loadViewer reads the session behind ctx and its active village.
func loadViewer(bus *cqrs.QueryBus) func(ctx context.Context) viewer {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](bus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](bus)
	return func(ctx context.Context) viewer {
		var v viewer
		session, err := getSession(ctx, active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(ctx)})
		if err != nil {
			return v
		}
		v.Username = session.Username
		if village, err := getVillage(ctx, village_overview.Query{VillageID: session.ActiveVillageID}); err == nil {
			v.Village = village.Data
		}
		return v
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
	viewerOf := loadViewer(bus)

	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(karteDataRequest)
		who := viewerOf(ctx)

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

		tiles := grid(world.Data, cluster.Rows)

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
			Username: who.Username,
			Village:  who.Village,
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
	Village  *village_overview.Village // the viewer's active village, for the resource bar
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
	viewerOf := loadViewer(bus)

	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(karteDefaultRequest)
		who := viewerOf(ctx)

		world, err := getWorld(ctx, world_map.Query{WorldId: req.worldID})

		if err != nil {
			// world not found
			return nil, err
		}

		// centre on the active village; the session itself knows no
		// coordinate (SessionReadModel.Coordinate is never set)
		if who.Village == nil {
			return nil, errors.New("no active village")
		}
		centre := who.Village.Coordinate

		cluster, err := getCluster(ctx, world_map.ClusterQuery{
			WorldID: req.worldID,
			X:       centre.X(),
			Y:       centre.Y(),
			Zoom:    req.zoom,
		})
		_ = cluster
		if err != nil {
			return nil, err
		}

		tiles := grid(world.Data, cluster.Rows)

		return karteResponse{
			ID:       world.Data.Id(centre),
			X:        centre.X(),
			Y:        centre.Y(),
			North:    world.Data.Id(world.Data.Relative(centre, 0, 1)),
			South:    world.Data.Id(world.Data.Relative(centre, 0, -1)),
			East:     world.Data.Id(world.Data.Relative(centre, 1, 0)),
			West:     world.Data.Id(world.Data.Relative(centre, -1, 0)),
			FarNorth: world.Data.Id(world.Data.Relative(centre, 0, req.zoom)),
			FarSouth: world.Data.Id(world.Data.Relative(centre, 0, -req.zoom)),
			FarEast:  world.Data.Id(world.Data.Relative(centre, req.zoom, 0)),
			FarWest:  world.Data.Id(world.Data.Relative(centre, -req.zoom, 0)),
			Username: who.Username,
			Village:  who.Village,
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

// coordinateRequest is the coordinate box's submission.
type coordinateRequest struct {
	worldID uuid.UUID
	x, y    int
}

// makeCentreOnCoordinate turns the coordinate box into the map URL centred
// on that tile, as karte.php did with xp/yp.
func makeCentreOnCoordinate(bus *cqrs.QueryBus) endpoint.Endpoint {
	getWorld := cqrs.NewQueryGateway[world_map.Query, *world_map.ReadModel](bus)
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(coordinateRequest)
		world, err := getWorld(ctx, world_map.Query{WorldId: req.worldID})
		if err != nil {
			return nil, err
		}
		coordinate, err := world.Data.GetCoordinate(req.x, req.y)
		if err != nil {
			return nil, err
		}
		return fmt.Sprintf("/%s/karte?z=%d&c=a0", req.worldID, world.Data.Id(coordinate)), nil
	}
}
