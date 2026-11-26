package world

import "math/rand"

// tileFactory produces a single Tile, using the enclosing generator's
// seeded random source for any tile-level randomization (e.g. display
// layout variants).
type tileFactory func() Tile

// weightedTile pairs a Tile factory with its relative weight: how often it
// should occur relative to the other entries in the same weighted set.
type weightedTile struct {
	weight  int
	factory tileFactory
}

// villageWeights defines the relative occurrence of each village resource
// layout (wood-clay-iron-crop). See tileLayouts in tile.go for the layout
// ID to resource-string mapping.
func villageWeights(seeded *rand.Rand) []weightedTile {
	return []weightedTile{
		{10, func() Tile { return NewVillage(1, uint64(seeded.Intn(9)+1)) }},  // 3-3-3-9
		{80, func() Tile { return NewVillage(2, uint64(seeded.Intn(9)+1)) }},  // 3-4-5-6
		{310, func() Tile { return NewVillage(3, uint64(seeded.Intn(9)+1)) }}, // 4-4-4-6
		{80, func() Tile { return NewVillage(4, uint64(seeded.Intn(9)+1)) }},  // 4-5-3-6
		{80, func() Tile { return NewVillage(5, uint64(seeded.Intn(9)+1)) }},  // 5-3-4-6
		{10, func() Tile { return NewVillage(6, uint64(seeded.Intn(9)+1)) }},  // 1-1-1-15
		{30, func() Tile { return NewVillage(7, uint64(seeded.Intn(9)+1)) }},  // 4-4-3-7
		{30, func() Tile { return NewVillage(8, uint64(seeded.Intn(9)+1)) }},  // 3-4-4-7
		{30, func() Tile { return NewVillage(9, uint64(seeded.Intn(9)+1)) }},  // 4-3-4-7
		{80, func() Tile { return NewVillage(10, uint64(seeded.Intn(9)+1)) }}, // 3-5-4-6
		{80, func() Tile { return NewVillage(11, uint64(seeded.Intn(9)+1)) }}, // 4-3-5-6
		{80, func() Tile { return NewVillage(12, uint64(seeded.Intn(9)+1)) }}, // 5-4-3-6
	}
}

// oasisWeights defines the relative occurrence of each oasis boost variant.
func oasisWeights() []weightedTile {
	return []weightedTile{
		{8, func() Tile { return NewOasis(1) }},  // +25% wood
		{8, func() Tile { return NewOasis(2) }},  // +25% wood
		{8, func() Tile { return NewOasis(3) }},  // +25% wood, +25% crop
		{8, func() Tile { return NewOasis(4) }},  // +25% clay
		{8, func() Tile { return NewOasis(5) }},  // +25% clay
		{8, func() Tile { return NewOasis(6) }},  // +25% clay, +25% crop
		{8, func() Tile { return NewOasis(7) }},  // +25% iron
		{8, func() Tile { return NewOasis(8) }},  // +25% iron
		{8, func() Tile { return NewOasis(9) }},  // +25% iron, +25% crop
		{8, func() Tile { return NewOasis(10) }}, // +25% crop
		{8, func() Tile { return NewOasis(11) }}, // +25% crop
		{8, func() Tile { return NewOasis(12) }}, // +25% crop, +25% crop
	}
}

// generateTiles builds the tile layout for the given World and seed.
// Generation is deterministic: the same (World, seed) pair always produces
// the same layout.
//
// The map is toroidal, so there are no border tiles — every coordinate is
// generated the same way, with one exception: the center tile (0|0) is
// always a fixed type-3 village.
func generateTiles(w *World, seed rand.Source) map[Coordinate]Tile {
	seeded := rand.New(seed)
	equator := w.HalfAxis()
	tiles := make(map[Coordinate]Tile, w.Size()*w.Size())

	weightedTiles := append(villageWeights(seeded), oasisWeights()...)

	totalWeight := 0
	for _, wt := range weightedTiles {
		totalWeight += wt.weight
	}

	for x := -equator; x <= equator; x++ {
		for y := -equator; y <= equator; y++ {
			coord, _ := w.GetCoordinate(x, y)

			var tile Tile
			switch {
			case x == 0 && y == 0:
				// Center tile is always a fixed type-3 village.
				tile = NewVillage(3, uint64(seeded.Intn(9)+1))
			default:
				tile = rollWeightedTile(seeded, weightedTiles, totalWeight)
			}
			tiles[coord] = tile
		}
	}
	return tiles
}

// rollWeightedTile picks a Tile from weightedTiles according to their
// relative weights, using totalWeight as the precomputed sum of all
// weights.
func rollWeightedTile(seeded *rand.Rand, weightedTiles []weightedTile, totalWeight int) Tile {
	roll := seeded.Intn(totalWeight)
	for _, wt := range weightedTiles {
		if roll < wt.weight {
			return wt.factory()
		}
		roll -= wt.weight
	}
	// Unreachable as long as totalWeight equals the sum of all weights.
	return 0
}
