package world

import "math/rand"

// Map is a generated tile layout over a World. It owns tile storage and
// lookups; a World has no knowledge of it.
type Map interface {
	// ViewTile returns the Tile at c, or TileOutOfBounds if no tile exists
	// at that coordinate.
	ViewTile(c Coordinate) (Tile, error)

	// ViewCluster returns the tiles in a (zoom x zoom) square centered on
	// centeredAt, keyed by normalized x then y. The square wraps around
	// the world's edges as needed.
	ViewCluster(centeredAt Coordinate, zoom int) (map[int]map[int]Tile, error)
}

// tileMap is the default Map implementation: a fully generated, in-memory
// tile layout for a given World.
type tileMap struct {
	world *World
	tiles map[Coordinate]Tile
}

// Generate builds a new Map for the given World and seed. Generation is
// deterministic for a given (World, seed) pair.
func Generate(w *World, seed rand.Source) Map {
	return &tileMap{
		world: w,
		tiles: generateTiles(w, seed),
	}
}

// ViewTile returns the Tile at c, or TileOutOfBounds if no tile exists at
// that coordinate.
func (m *tileMap) ViewTile(c Coordinate) (Tile, error) {
	tile, ok := m.tiles[c]
	if !ok {
		return 0, TileOutOfBounds
	}
	return tile, nil
}

// ViewCluster returns the tiles in a (zoom x zoom) square centered on
// centeredAt, keyed by normalized x then y. The square wraps around the
// world's edges as needed.
func (m *tileMap) ViewCluster(centeredAt Coordinate, zoom int) (map[int]map[int]Tile, error) {
	tiles := make(map[int]map[int]Tile)
	for x := centeredAt.X() - (zoom / 2); x < centeredAt.X()+(zoom/2)+1; x++ {
		row := make(map[int]Tile)
		for y := centeredAt.Y() - (zoom / 2); y < centeredAt.Y()+(zoom/2)+1; y++ {
			pos, _ := m.world.GetCoordinate(x, y)
			row[pos.Y()] = m.tiles[pos]
		}
		tiles[m.world.Normalize(x)] = row
	}
	return tiles, nil
}
