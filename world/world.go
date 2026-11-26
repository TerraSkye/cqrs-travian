package world

import (
	"errors"
	"math"
)

var (
	// InvalidSize is returned when a World is constructed with an even size.
	// Size must be odd (size = 2*halfAxis + 1) so the map has a symmetric
	// half-axis around zero.
	InvalidSize = errors.New("invalid size")

	// TileOutOfBounds is returned when a coordinate or id falls outside the
	// bounds of a World.
	TileOutOfBounds = errors.New("world is out of bounds")
)

// World is the coordinate geometry for a toroidal (wrap-around) map. It is
// responsible for building, wrapping, and measuring distance between
// Coordinates. It has no knowledge of tiles, seeds, or map generation —
// see Map for that.
type World struct {
	size int
}

// NewWorld creates a World with the given size. Size must be odd:
// size = 2*halfAxis + 1, the number of tiles along one axis of the map
// (e.g. size 801 covers x/y from -400 to 400 inclusive).
func NewWorld(size int) *World {
	if size <= 0 || size%2 == 0 {
		panic(InvalidSize)
	}
	return &World{size: size}
}

// Size returns the number of tiles along one axis of the map.
func (w *World) Size() int {
	return w.size
}

// HalfAxis returns the half-axis (equator) of the world, e.g. 400 for a
// size-801 world. This is the canonical value used by the distance/wrap
// math; valid coordinate values along either axis range from -HalfAxis()
// to +HalfAxis() inclusive.
func (w *World) HalfAxis() int {
	return w.size / 2
}

// GetCoordinate returns the normalized Coordinate for the given raw x, y
// values, wrapping either axis if it falls outside the world's range.
func (w *World) GetCoordinate(x, y int) (Coordinate, error) {
	return w.newCoordinate(x, y), nil
}

// GetCoordinateById returns the Coordinate for a given tile id, as produced
// by Id. Returns TileOutOfBounds if id does not correspond to any tile on
// this World.
func (w *World) GetCoordinateById(id int) (Coordinate, error) {
	if id < 0 || id > (w.size*w.size-1) {
		return Coordinate{}, TileOutOfBounds
	}
	equator := w.HalfAxis()
	x := id/w.size - equator
	y := id%w.size - equator
	return w.newCoordinate(x, y), nil
}

// Id returns a unique, dense integer id for c within this World, suitable
// for indexing into a flat array of tiles. It is the inverse of
// GetCoordinateById.
func (w *World) Id(c Coordinate) int {
	equator := w.HalfAxis()
	return (c.x+equator)*w.size + c.y + equator
}

// Relative returns the coordinate offset by (dx, dy) from c, wrapping
// around the world if the result falls outside its range.
func (w *World) Relative(c Coordinate, dx, dy int) Coordinate {
	return w.newCoordinate(c.x+dx, c.y+dy)
}

// Normalize wraps a single raw axis value into this world's valid range.
// Use this when only one wrapped axis is needed (e.g. a map key) and
// constructing a full Coordinate would be wasteful or awkward.
func (w *World) Normalize(x int) int {
	return w.abs(x)
}

// newCoordinate builds a normalized Coordinate for this world.
func (w *World) newCoordinate(x, y int) Coordinate {
	return Coordinate{
		x: w.abs(x),
		y: w.abs(y),
	}
}

// abs normalizes a raw (possibly overflowed) axis value into the world's
// valid range, wrapping around the equator as many times as needed.
func (w *World) abs(value int) int {
	equator := w.HalfAxis()
	normalized := equator + value
	normalized = normalized % w.size
	normalized = normalized - equator
	if normalized < -equator {
		normalized += w.size
	}
	return normalized
}

// delta returns the signed shortest distance from b to a along one axis,
// wrapping around the torus. Equivalent to min(|a-b|, size-|a-b|) but
// branchless and sign-preserving, so the result also carries direction.
//
// This is the canonical formula used by the Travian community's kirilloid
// distance calculator, adapted to this package's size/halfAxis naming.
func (w *World) delta(a, b int) int {
	equator := w.HalfAxis()
	return (a-b+(3*equator+1))%w.size - equator
}

// Distance returns the toroidal (wrap-around) Euclidean distance between
// two coordinates on this world.
func (w *World) Distance(a, b Coordinate) float64 {
	dx := w.delta(a.x, b.x)
	dy := w.delta(a.y, b.y)
	return math.Hypot(float64(dx), float64(dy))
}
