package world_map

import (
	"context"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/world"
	"fmt"

	"github.com/google/uuid"
)

// ClusterQuery requests a square of tiles centered on (X, Y), Zoom tiles
// wide (e.g. Zoom=7 for the classic 7x7 map view).
type ClusterQuery struct {
	WorldID uuid.UUID
	X, Y    int
	Zoom    int
}

func (q ClusterQuery) ID() []byte {
	return []byte(fmt.Sprintf("%s:%d:%d:%d", q.WorldID, q.X, q.Y, q.Zoom))
}

// MapTile is a single enriched tile for rendering on karte: the raw tile
// data plus whatever village sits on it, if any.
type MapTile struct {
	X, Y          int
	TileType      world.TileType
	IsOasis       bool
	LayoutID      uint64 // 1-12; for oases this matches the original client's o1.gif..o12.gif sprite numbering
	LayoutStr     string
	DisplayLayout uint64 // 1-9; for normal fields this matches the original client's t1.gif..t9.gif sprite numbering
	Boost1        world.Boost
	Boost2        world.Boost
	HasVillage    bool
	VillageID     uuid.UUID
	VillageName   string
	OwnerUsername string
	OwnerTribe    support.Tribe
	IsCapital     bool
}

// ClusterReadModel is the requested square of tiles, in row-major order
// (outer slice is a row of constant Y, inner slice varies X) so templates
// can range over it directly without needing map indexing.
type ClusterReadModel struct {
	Found bool
	Rows  [][]MapTile
}

func HandleClusterQuery(ctx context.Context, query ClusterQuery) (*ClusterReadModel, error) {
	mu.Lock()
	defer mu.Unlock()

	w, ok := worldMaps[query.WorldID]
	if !ok {
		return &ClusterReadModel{Found: false}, nil
	}
	tiles, ok := tileMaps[query.WorldID]
	if !ok {
		return &ClusterReadModel{Found: false}, nil
	}
	byCoord := villages[query.WorldID]

	zoom := query.Zoom
	if zoom <= 0 {
		zoom = 7
	}
	half := zoom / 2

	rm := &ClusterReadModel{Found: true}
	for dy := half; dy >= -half; dy-- {
		var row []MapTile
		for dx := -half; dx <= half; dx++ {
			coord, err := w.GetCoordinate(query.X+dx, query.Y+dy)
			if err != nil {
				continue
			}
			tile, err := tiles.ViewTile(coord)
			if err != nil {
				continue
			}

			mt := MapTile{
				X:             coord.X(),
				Y:             coord.Y(),
				TileType:      tile.Type(),
				IsOasis:       tile.Type() == world.Oasis,
				LayoutID:      tile.LayoutID(),
				LayoutStr:     tile.LayoutStr(),
				DisplayLayout: tile.DisplayLayout(),
				Boost1:        tile.Boost1(),
				Boost2:        tile.Boost2(),
			}
			if v, ok := byCoord[coord]; ok {
				mt.HasVillage = true
				mt.VillageID = v.VillageID
				mt.VillageName = v.Name
				mt.OwnerUsername = v.Owner
				mt.OwnerTribe = v.Tribe
				mt.IsCapital = v.IsCapital
			}
			row = append(row, mt)
		}
		rm.Rows = append(rm.Rows, row)
	}
	return rm, nil
}

// VillageLocationQuery resolves a village's coordinate, used to center the
// map on the player's active village.
type VillageLocationQuery struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
}

func (q VillageLocationQuery) ID() []byte {
	return []byte(q.WorldID.String() + ":" + q.VillageID.String())
}

type VillageLocationReadModel struct {
	Found bool
	X, Y  int
}

func HandleVillageLocationQuery(ctx context.Context, query VillageLocationQuery) (*VillageLocationReadModel, error) {
	mu.Lock()
	defer mu.Unlock()

	for coord, v := range villages[query.WorldID] {
		if v.VillageID == query.VillageID {
			return &VillageLocationReadModel{Found: true, X: coord.X(), Y: coord.Y()}, nil
		}
	}
	return &VillageLocationReadModel{Found: false}, nil
}

// VillageByNameQuery finds a village of a world by its name, as a2b.php's
// "Village:" box did (Database::getVillageByName); the first match wins.
type VillageByNameQuery struct {
	WorldID uuid.UUID
	Name    string
}

func (q VillageByNameQuery) ID() []byte {
	return []byte(q.WorldID.String() + ":" + q.Name)
}

type VillageByNameReadModel struct {
	Found bool
	X, Y  int
}

func HandleVillageByNameQuery(ctx context.Context, query VillageByNameQuery) (*VillageByNameReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()
	for coord, v := range villages[query.WorldID] {
		if v.Name == query.Name {
			return &VillageByNameReadModel{Found: true, X: coord.X(), Y: coord.Y()}, nil
		}
	}
	return &VillageByNameReadModel{Found: false}, nil
}
