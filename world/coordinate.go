package world

import (
	"errors"
	"fmt"
)

var InvalidSize = errors.New("invalid size")

type Coordinate struct {
	coordinate
}

func (c *Coordinate) String() string {
	return fmt.Sprintf("(%d|%d)", c.coordinate.x, c.coordinate.y)
}

type coordinate struct {
	size int
	x    int
	y    int
}

func NewCoordinate(size int, x int, y int) (Coordinate, error) {
	if size%2 == 0 {
		return Coordinate{}, InvalidSize
	}
	c := Coordinate{
		coordinate{
			size: size,
			x:    abs(size, x),
			y:    abs(size, y),
		},
	}
	return c, nil
}

func (c *Coordinate) X() int {
	return c.x
}

func (c *Coordinate) Y() int {
	return c.y
}

func (c *coordinate) Id() int {
	equator := c.size / 2

	return ((c.x + equator) * c.size) + c.y + equator
}

func (c coordinate) Relative(x int, y int) *Coordinate {

	if x < 0 && c.x < 0 || x > 0 && c.x > 0 || x > 0 && c.x < 0 {
		c.x = abs(c.size, c.x+x)
	} else {
		c.x = abs(c.size, c.x-(x*-1))
	}

	if y < 0 && c.y < 0 || y > 0 && c.y > 0 || y > 0 && c.y < 0 {
		c.y = abs(c.size, c.y+y)
	} else {
		c.y = abs(c.size, c.y-(y*-1))
	}

	return &Coordinate{c}
}

func abs(size int, value int) int {
	equator := size / 2
	// since we work with negative coordinates, we add half the map to it, that way we get positive coordinates only
	absoluteCoordinate := equator + value
	// we do modules of the map
	absoluteCoordinate = absoluteCoordinate % size
	// now we remove te equator again to get the negative
	absoluteCoordinate = absoluteCoordinate - equator
	// if the absolute coordinate is bigger then half the map, we have to add the size once more.
	if absoluteCoordinate < equator*-1 {
		absoluteCoordinate = absoluteCoordinate + size
	}
	// now we have resolved the overflow of a coordinate.
	return absoluteCoordinate
}

func (c *Coordinate) Quadrant() Quadrant {
	if c.x <= 0 && c.y >= 0 {
		return QuadrantNW
	} else if c.x >= 0 && c.y >= 0 {
		return QuadrantNE
	} else if c.x <= 0 && c.y <= 0 {
		return QuadrantSW
	} else if c.x >= 0 && c.y <= 0 {
		return QuadrantNW
	} else {
		return QuadrantRandom
	}
}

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
