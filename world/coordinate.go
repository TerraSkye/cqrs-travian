package world

import (
	"encoding/json"
	"fmt"
	"math"
)

// Coordinate is a point on a World's grid.
//
// A Coordinate is always normalized (wrapped) for whichever World produced
// it, so two Coordinates representing the same tile on the same World are
// guaranteed to be equal — safe to use as map keys or to compare with ==.
//
// Coordinate has no exported constructor: it must be obtained from a World
// (via GetCoordinate, GetCoordinateById, or Relative) so that guarantee
// always holds. The zero value is a valid Coordinate (0|0), but Coordinates
// from two different Worlds should never be compared or mixed, since
// normalization is relative to a specific World's size.
type Coordinate struct {
	x int
	y int
}

// X returns the coordinate's x-axis value.
func (c Coordinate) X() int { return c.x }

// Y returns the coordinate's y-axis value.
func (c Coordinate) Y() int { return c.y }

// String returns a human-readable representation, e.g. "(3|-12)".
func (c Coordinate) String() string {
	return fmt.Sprintf("(%d|%d)", c.x, c.y)
}

// Quadrant returns which quadrant of the map c falls in, relative to the
// center (0|0). Coordinates lying exactly on an axis belong to both
// adjacent quadrants (e.g. (0|5) is both NW and NE).
//
// Not to be confused with World.HalfAxis, which is an unrelated numeric
// value (the half-axis span of a World).
func (c Coordinate) Quadrant() Quadrant {
	switch {
	case c.x <= 0 && c.y >= 0:
		return QuadrantNW
	case c.x >= 0 && c.y >= 0:
		return QuadrantNE
	case c.x <= 0 && c.y <= 0:
		return QuadrantSW
	case c.x >= 0 && c.y <= 0:
		return QuadrantSE
	default:
		return QuadrantRandom
	}
}

// MarshalJSON encodes c as {"x":<x>,"y":<y>}.
func (c Coordinate) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		X int `json:"x"`
		Y int `json:"y"`
	}{c.x, c.y})
}

// UnmarshalJSON decodes c from {"x":<x>,"y":<y>}.
//
// It bypasses the normal construction path (World.GetCoordinate et al.), so
// a Coordinate produced this way is not guaranteed to be normalized for any
// particular World.
func (c *Coordinate) UnmarshalJSON(data []byte) error {
	var raw struct {
		X int `json:"x"`
		Y int `json:"y"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	c.x = raw.X
	c.y = raw.Y
	return nil
}

// Distance is the distance between two coordinates in fields on a world of
// size tiles per axis, which wraps around at its edges, as
// Generator::procDistanceTime measured it.
func Distance(a, b Coordinate, size int) float64 {
	dx := abs(a.x - b.x)
	dy := abs(a.y - b.y)
	if size > 0 {
		if dx > size/2 {
			dx = size - dx
		}
		if dy > size/2 {
			dy = size - dy
		}
	}
	return math.Sqrt(float64(dx*dx + dy*dy))
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// NewCoordinate is a coordinate as given, without a world's wrapping.
func NewCoordinate(x, y int) Coordinate { return Coordinate{x: x, y: y} }
