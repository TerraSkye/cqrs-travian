package support

type Quadrant string

const (
	QuadrantNW     Quadrant = "nw"     // North-West: x < 0, y > 0
	QuadrantNE     Quadrant = "ne"     // North-East: x > 0, y > 0
	QuadrantSW     Quadrant = "sw"     // South-West: x < 0, y < 0
	QuadrantSE     Quadrant = "se"     // South-East: x > 0, y < 0
	QuadrantRandom Quadrant = "random" // any
)

func isInQuadrant(x, y int, quadrant Quadrant) bool {
	switch quadrant {
	case QuadrantNW:
		return x <= 0 && y >= 0
	case QuadrantNE:
		return x >= 0 && y >= 0
	case QuadrantSW:
		return x <= 0 && y <= 0
	case QuadrantSE:
		return x >= 0 && y <= 0
	case QuadrantRandom:
		return true
	default:
		return true
	}
}

func (q Quadrant) IsValid() bool {
	switch q {
	case QuadrantNW, QuadrantNE, QuadrantSW, QuadrantSE:
		return true
	default:
		return false
	}
}
