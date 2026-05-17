package preffered_quadrant

import (
	"cqrs-travian/engine/slices/join_world"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"math"
	"math/rand"
)

// calculateSpawnRadius calculates the minimum and maximum spawn radius squared
// based on the elapsed ticks since game start.
//
// Formula:
//   - effectiveExpansion = ticksElapsed / TICKS_PER_EXPANSION * WORLD_SPEED
//   - radiusMin² = (2 * effectiveExpansion)²
//   - radiusMax² = (4 * effectiveExpansion)²
func calculateSpawnRadius(ticksElapsed int64, worldMax int) (radiusMinSq, radiusMaxSq int64) {
	effectiveExpansion := float64(ticksElapsed) / float64(join_world.TicksPerExpansion) * join_world.WorldSpeed

	radiusMin := 2 * effectiveExpansion
	radiusMax := 4 * effectiveExpansion

	// Ensure minimum spawn radius at game start
	if radiusMin < float64(join_world.MinSpawnRadius) {
		radiusMin = float64(join_world.MinSpawnRadius)
	}
	if radiusMax < float64(join_world.MinSpawnRadius*2) {
		radiusMax = float64(join_world.MinSpawnRadius * 2)
	}

	radiusMinSq = int64(math.Floor(radiusMin * radiusMin))
	radiusMaxSq = int64(math.Floor(radiusMax * radiusMax))

	// Clamp to world bounds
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
// Quadrant constraints:
//   - NW: x <= 0 AND y >= 0
//   - NE: x >= 0 AND y >= 0
//   - SW: x <= 0 AND y <= 0
//   - SE: x >= 0 AND y <= 0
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
//
// Algorithm:
//  1. Calculate spawn radius based on ticks elapsed
//  2. Find all valid tiles within radius ring and quadrant
//  3. Randomly select one tile from results
//  4. If no tiles found in quadrant, try other quadrants or expand radius
func findFirstAvailableTile(s join_world.state, quadrant support.Quadrant) (world.Coordinate, bool) {

	random := rand.New(s.seed)

	worldSize := s.world.Size()
	halfSize := worldSize / 2

	ticksElapsed := s.currentTick - s.gameStartTick
	radiusMinSq, radiusMaxSq := calculateSpawnRadius(ticksElapsed, halfSize)

	// Collect all valid tiles within the radius ring and quadrant
	validTiles := collectValidTiles(s, radiusMinSq, radiusMaxSq, quadrant)

	// If tiles found, randomly select one
	if len(validTiles) > 0 {
		return validTiles[random.Intn(len(validTiles))], true
	}

	// Fallback: try other quadrants if none found in preferred quadrant
	if quadrant != support.QuadrantRandom {
		otherQuadrants := []support.Quadrant{
			support.QuadrantNW, support.QuadrantNE,
			support.QuadrantSW, support.QuadrantSE,
		}
		// Shuffle to randomize fallback order
		random.Shuffle(len(otherQuadrants), func(i, j int) {
			otherQuadrants[i], otherQuadrants[j] = otherQuadrants[j], otherQuadrants[i]
		})

		for _, q := range otherQuadrants {
			if q == quadrant {
				continue
			}
			validTiles = collectValidTiles(s, radiusMinSq, radiusMaxSq, q)
			if len(validTiles) > 0 {
				return validTiles[random.Intn(len(validTiles))], true
			}
		}
	}

	// Final fallback: expand radius to entire map
	maxRadiusSq := int64(halfSize * halfSize)
	validTiles = collectValidTiles(s, 0, maxRadiusSq, support.QuadrantRandom)
	if len(validTiles) > 0 {
		return validTiles[random.Intn(len(validTiles))], true
	}

	// No available tiles in entire map
	return world.Coordinate{}, false
}

// collectValidTiles finds all valid spawn tiles within the given radius ring and quadrant.
func collectValidTiles(s join_world.state, radiusMinSq, radiusMaxSq int64, quadrant support.Quadrant) []world.Coordinate {
	var validTiles []world.Coordinate
	worldSize := s.world.Size()
	halfSize := worldSize / 2

	// Iterate through all coordinates within potential range
	for x := -halfSize; x <= halfSize; x++ {
		for y := -halfSize; y <= halfSize; y++ {
			// Check distance from center (radius constraint)
			distSq := int64(x*x + y*y)
			if distSq < radiusMinSq || distSq > radiusMaxSq {
				continue
			}

			// Check quadrant constraint
			if !isInQuadrant(x, y, quadrant) {
				continue
			}

			// Check if valid spawn tile
			if coord, valid := isValidSpawnTile(s, x, y); valid {
				validTiles = append(validTiles, coord)
			}
		}
	}

	return validTiles
}

// isValidSpawnTile checks if a tile at (x, y) is a valid spawn location.
// Returns the coordinate if valid, along with a boolean indicating validity.
func isValidSpawnTile(s join_world.state, x, y int) (world.Coordinate, bool) {
	coordinate, err := s.world.GetCoordinate(x, y)
	if err != nil {
		return world.Coordinate{}, false
	}

	tile, err := s.world.ViewTile(coordinate)
	if err != nil {
		return world.Coordinate{}, false
	}

	// Must be village tile (not oasis)
	if tile.Type() == world.Oasis {
		return world.Coordinate{}, false
	}

	// Must be 4-4-4-6 layout
	if tile.LayoutID() != join_world.AllowedLayoutID {
		return world.Coordinate{}, false
	}

	// Must not be occupied
	c := join_world.coord{X: x, Y: y}
	if _, ok := s.occupiedTiles[c]; ok {
		return world.Coordinate{}, false
	}

	return coordinate, true
}
