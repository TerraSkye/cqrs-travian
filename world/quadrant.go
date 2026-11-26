package world

// Quadrant identifies one quadrant of the map relative to its center (0|0).
type Quadrant string

const (
	// QuadrantNW is the North-West quadrant: x <= 0, y >= 0.
	QuadrantNW Quadrant = "nw"
	// QuadrantNE is the North-East quadrant: x >= 0, y >= 0.
	QuadrantNE Quadrant = "ne"
	// QuadrantSW is the South-West quadrant: x <= 0, y <= 0.
	QuadrantSW Quadrant = "sw"
	// QuadrantSE is the South-East quadrant: x >= 0, y <= 0.
	QuadrantSE Quadrant = "se"
	// QuadrantRandom matches any quadrant.
	QuadrantRandom Quadrant = "random"
)

// IsValid reports whether q is one of the four concrete quadrants
// (NW, NE, SW, SE). QuadrantRandom and any other value are not valid.
func (q Quadrant) IsValid() bool {
	switch q {
	case QuadrantNW, QuadrantNE, QuadrantSW, QuadrantSE:
		return true
	default:
		return false
	}
}
