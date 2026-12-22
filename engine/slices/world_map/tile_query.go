package world_map

import (
	"context"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/world"
	"errors"
	"strconv"

	"github.com/google/uuid"
)

// TileQuery asks what is at a coordinate of a world: the tile and whether
// a village stands there.
type TileQuery struct {
	WorldID uuid.UUID
	X, Y    int
}

func (q TileQuery) ID() []byte {
	return []byte(q.WorldID.String() + ":" + strconv.Itoa(q.X) + "|" + strconv.Itoa(q.Y))
}

type TileReadModel struct {
	Coordinate world.Coordinate
	Tile       world.Tile
	IsVillage  bool          // a village tile (not an oasis)
	Occupied   bool          // a village stands there
	VillageID  uuid.UUID     // the village standing there, if any
	Village    string        // its name
	Owner      string        // its owner's username
	OwnerTribe support.Tribe // its owner's tribe
	IsCapital  bool
	TileID     int // the tile's id on the map, for map links
	Size       int // the world's size, for distances

	// IsOasis is an oasis tile; OasisID is its aggregate's id
	// (support.OasisID) and Seed the world's seed its first animals are
	// rolled from (support.InitialOasisAnimals); Speed is the world's.
	IsOasis bool
	OasisID uuid.UUID
	Seed    int64
	Speed   int
}

func HandleTileQuery(ctx context.Context, query TileQuery) (*TileReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()
	w, ok := worldMaps[query.WorldID]
	if !ok {
		return nil, errors.New("no active world")
	}
	coord, err := w.GetCoordinate(query.X, query.Y)
	if err != nil {
		return nil, err
	}
	tile, err := tileMaps[query.WorldID].ViewTile(coord)
	if err != nil {
		return nil, err
	}
	info, occupied := villages[query.WorldID][coord]
	settings := worldSettings[query.WorldID]
	rm := &TileReadModel{
		Coordinate: coord,
		Tile:       tile,
		IsVillage:  tile.Type() == world.Village,
		Occupied:   occupied,
		VillageID:  info.VillageID,
		Village:    info.Name,
		Owner:      info.Owner,
		OwnerTribe: info.Tribe,
		IsCapital:  info.IsCapital,
		TileID:     w.Id(coord),
		Size:       w.Size(),
		IsOasis:    tile.Type() == world.Oasis,
		Seed:       settings.seed,
		Speed:      settings.speed,
	}
	if rm.IsOasis {
		rm.OasisID = support.OasisID(query.WorldID, rm.TileID)
	}
	return rm, nil
}
