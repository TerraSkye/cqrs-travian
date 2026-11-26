package spawnable_tiles_collection

import (
	"context"
	"cqrs-travian/infra"
	"cqrs-travian/world"
)

type Query struct {
	Quadrant world.Quadrant
}

func (q Query) ID() []byte {
	return []byte(q.Quadrant)
}

type ReadModel struct {
	Data []world.Coordinate
}

// HandleQuery returns every currently-spawnable 4-4-4-6 tile within the
// current spawn ring, optionally restricted to a single quadrant. Callers
// (e.g. join_world) are responsible for picking a tile from the result —
// this query only reports candidates.
func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()

	quadrants := []world.Quadrant{world.QuadrantNW, world.QuadrantNE, world.QuadrantSW, world.QuadrantSE}

	if query.Quadrant != world.QuadrantRandom {
		quadrants = []world.Quadrant{query.Quadrant}
	}

	rm := &ReadModel{}
	for _, q := range quadrants {
		for coord := range availableTiles[q] {
			if withinSpawnRing(coord) {
				rm.Data = append(rm.Data, coord)
			}
		}
	}

	return rm, nil
}

func withinSpawnRing(c world.Coordinate) bool {
	x, y := c.X(), c.Y()
	distSq := int64(x*x + y*y)
	return distSq >= radiusMinSq && distSq <= radiusMaxSq
}
