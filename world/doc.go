// Package world implements a toroidal (wrap-around) game map.
//
// The map has no true edges: moving past the eastern edge brings you out on
// the western edge, and likewise for north/south. Coordinates, distances,
// and adjacency all account for this wrapping.
//
// The package is split into three areas of responsibility:
//
//   - World (world.go, coordinate.go, quadrant.go): pure coordinate geometry.
//     Knows how to build, wrap, and measure distance between Coordinates.
//     Has no knowledge of tiles, seeds, or map generation.
//   - Map (map.go, generate.go): tile layout and generation. Depends on a
//     World for coordinate wrapping, but a World has no knowledge of Map.
//   - Tile (tile.go): a compact bitfield representation of a single map
//     tile (village or oasis), independent of both World and Map.
package world
