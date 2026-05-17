package spawnable_tiles_collection

import (
	"cqrs-travian/engine/slices/join_world"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"math"
	"math/rand"
)

// spawnState holds the world state needed for spawn tile selection.
type spawnState struct {
	seed          rand.Source
	w             world.World
	currentTick   int64
	gameStartTick int64
	occupiedTiles map[world.Coordinate]struct{}
}

// calculateSpawnRadius calculates the minimum and maximum spawn radius squared
// based on the elapsed ticks since game start.
func calculateSpawnRadius(ticksElapsed int64, worldMax int) (radiusMinSq, radiusMaxSq int64) {
	effectiveExpansion := float64(ticksElapsed) / float64(join_world.TicksPerExpansion) * join_world.WorldSpeed

	radiusMin := 2 * effectiveExpansion
	radiusMax := 4 * effectiveExpansion

	if radiusMin < float64(join_world.MinSpawnRadius) {
		radiusMin = float64(join_world.MinSpawnRadius)
	}
	if radiusMax < float64(join_world.MinSpawnRadius*2) {
		radiusMax = float64(join_world.MinSpawnRadius * 2)
	}

	radiusMinSq = int64(math.Floor(radiusMin * radiusMin))
	radiusMaxSq = int64(math.Floor(radiusMax * radiusMax))

	maxRadiusSq := int64(worldMax * worldMax)
	if radiusMinSq > maxRadiusSq {
		radiusMinSq = maxRadiusSq
	}
	if radiusMaxSq > maxRadiusSq {
		radiusMaxSq = maxRadiusSq
	}

	return radiusMinSq, radiusMaxSq
}

// isInQuadrant checks if a coordinate (x, y) is within the given quadrant.
func isInQuadrant(x, y int, quadrant support.Quadrant) bool {
	switch quadrant {
	case support.QuadrantNW:
		return x <= 0 && y >= 0
	case support.QuadrantNE:
		return x >= 0 && y >= 0
	case support.QuadrantSW:
		return x <= 0 && y <= 0
	case support.QuadrantSE:
		return x >= 0 && y <= 0
	case support.QuadrantRandom:
		return true
	default:
		return true
	}
}

// findFirstAvailableTile finds an available 4-4-4-6 tile using tick-based radius expansion.
func findFirstAvailableTile(s spawnState, quadrant support.Quadrant) (world.Coordinate, bool) {
	random := rand.New(s.seed)

	worldSize := s.w.Size()
	halfSize := worldSize / 2

	ticksElapsed := s.currentTick - s.gameStartTick
	rMinSq, rMaxSq := calculateSpawnRadius(ticksElapsed, halfSize)

	validTiles := collectValidTiles(s, rMinSq, rMaxSq, quadrant)
	if len(validTiles) > 0 {
		return validTiles[random.Intn(len(validTiles))], true
	}

	if quadrant != support.QuadrantRandom {
		otherQuadrants := []support.Quadrant{
			support.QuadrantNW, support.QuadrantNE,
			support.QuadrantSW, support.QuadrantSE,
		}
		random.Shuffle(len(otherQuadrants), func(i, j int) {
			otherQuadrants[i], otherQuadrants[j] = otherQuadrants[j], otherQuadrants[i]
		})
		for _, q := range otherQuadrants {
			if q == quadrant {
				continue
			}
			validTiles = collectValidTiles(s, rMinSq, rMaxSq, q)
			if len(validTiles) > 0 {
				return validTiles[random.Intn(len(validTiles))], true
			}
		}
	}

	maxRadiusSq := int64(halfSize * halfSize)
	validTiles = collectValidTiles(s, 0, maxRadiusSq, support.QuadrantRandom)
	if len(validTiles) > 0 {
		return validTiles[random.Intn(len(validTiles))], true
	}

	return world.Coordinate{}, false
}

// collectValidTiles finds all valid spawn tiles within the given radius ring and quadrant.
func collectValidTiles(s spawnState, radiusMinSq, radiusMaxSq int64, quadrant support.Quadrant) []world.Coordinate {
	var validTiles []world.Coordinate
	worldSize := s.w.Size()
	halfSize := worldSize / 2

	for x := -halfSize; x <= halfSize; x++ {
		for y := -halfSize; y <= halfSize; y++ {
			distSq := int64(x*x + y*y)
			if distSq < radiusMinSq || distSq > radiusMaxSq {
				continue
			}
			if !isInQuadrant(x, y, quadrant) {
				continue
			}
			if coord, valid := isValidSpawnTile(s, x, y); valid {
				validTiles = append(validTiles, coord)
			}
		}
	}

	return validTiles
}

// isValidSpawnTile checks if a tile at (x, y) is a valid spawn location.
func isValidSpawnTile(s spawnState, x, y int) (world.Coordinate, bool) {
	coordinate, err := s.w.GetCoordinate(x, y)
	if err != nil {
		return world.Coordinate{}, false
	}

	tile, err := s.w.ViewTile(coordinate)
	if err != nil {
		return world.Coordinate{}, false
	}

	if tile.Type() == world.Oasis {
		return world.Coordinate{}, false
	}

	if tile.LayoutID() != join_world.AllowedLayoutID {
		return world.Coordinate{}, false
	}

	if _, ok := s.occupiedTiles[coordinate]; ok {
		return world.Coordinate{}, false
	}

	return coordinate, true
}
