package support

type Quadrant string

const (
	QuadrantNW     Quadrant = "nw"     // North-West: x < 0, y > 0
	QuadrantNE     Quadrant = "ne"     // North-East: x > 0, y > 0
	QuadrantSW     Quadrant = "sw"     // South-West: x < 0, y < 0
	QuadrantSE     Quadrant = "se"     // South-East: x > 0, y < 0
	QuadrantRandom Quadrant = "random" // any
)

func (q Quadrant) IsValid() bool {
	switch q {
	case QuadrantNW, QuadrantNE, QuadrantSW, QuadrantSE:
		return true
	default:
		return false
	}
}
