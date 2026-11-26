package world

import "fmt"

// tileLayouts maps a village/oasis layout ID to its human-readable resource
// production string (wood-clay-iron-crop), e.g. layout 1 -> "3-3-3-9".
// These are fixed and correspond to the map's tile resource bonuses.
var tileLayouts = map[uint64]string{
	1:  "3-3-3-9",
	2:  "3-4-5-6",
	3:  "4-4-4-6",
	4:  "4-5-3-6",
	5:  "5-3-4-6",
	6:  "1-1-1-15",
	7:  "4-4-3-7",
	8:  "3-4-4-7",
	9:  "4-3-4-7",
	10: "3-5-4-6",
	11: "4-3-5-6",
	12: "5-4-3-6",
}

// Tile is a single map tile (village or oasis), packed into a uint64
// bitfield for compact storage and fast comparison:
//
//	bits  0–2   boost1          (3 bits, 0-4)
//	bits  3–5   boost2          (3 bits, 0-4)
//	bits  6–9   layout ID       (4 bits, 1-12)
//	bits 10–13  display layout  (4 bits, 1-9)
//	bit     14  tile type       (1 bit, 0=Village, 1=Oasis)
//	bits 15+    reserved (unused)
//
// Boosts may be any combination, including duplicates, of the four
// resource boost types.
type Tile uint64

// Boost identifies a resource production boost a tile grants (fits in 3
// bits).
type Boost uint64

const (
	BoostNone Boost = 0
	BoostWood Boost = 1
	BoostClay Boost = 2
	BoostIron Boost = 3
	BoostCrop Boost = 4
)

// TileType identifies whether a Tile is a Village or an Oasis.
type TileType uint64

const (
	Village TileType = 0
	Oasis   TileType = 1
)

// NewTile creates a new encoded Tile.
//
// Parameters:
//   - tType: Village or Oasis.
//   - layoutID: the tile's resource layout variant (1-12 supported).
//   - displayLayout: the visual arrangement layout ID (1-9 supported).
//   - boost1, boost2: resource boosts granted by the tile. The order of
//     boost1 vs boost2 has no gameplay effect — (boost1, boost2) behaves
//     identically to (boost2, boost1) — but both are stored explicitly for
//     clarity and to leave room for future mechanics that might care.
func NewTile(tType TileType, layoutID uint64, displayLayout uint64, boost1, boost2 Boost) Tile {
	val := uint64(tType&1)<<14 |
		(displayLayout&0b1111)<<10 |
		(layoutID&0b1111)<<6 |
		(uint64(boost2)&0b111)<<3 |
		(uint64(boost1) & 0b111)

	return Tile(val)
}

// NewVillage creates a Village tile with the given resource layout and
// display layout. Villages carry no resource boosts.
func NewVillage(layoutID uint64, displayLayout uint64) Tile {
	return NewTile(Village, layoutID, displayLayout, BoostNone, BoostNone)
}

// NewOasis creates an Oasis tile. Its resource boosts are derived
// automatically from layoutID; display layout is always fixed to 1, since
// oases have no visual layout variants.
func NewOasis(layoutID uint64) Tile {
	const oasisDisplayLayout = 1

	var boost1, boost2 Boost
	switch layoutID {
	case 1, 2:
		boost1, boost2 = BoostWood, BoostNone
	case 3:
		boost1, boost2 = BoostWood, BoostCrop
	case 4, 5:
		boost1, boost2 = BoostClay, BoostNone
	case 6:
		boost1, boost2 = BoostClay, BoostCrop
	case 7, 8:
		boost1, boost2 = BoostIron, BoostNone
	case 9:
		boost1, boost2 = BoostIron, BoostCrop
	case 10, 11:
		boost1, boost2 = BoostCrop, BoostNone
	case 12:
		boost1, boost2 = BoostCrop, BoostCrop
	default:
		boost1, boost2 = BoostNone, BoostNone
	}

	return NewTile(Oasis, layoutID, oasisDisplayLayout, boost1, boost2)
}

// Type returns the tile's type (Village or Oasis).
func (t Tile) Type() TileType {
	return TileType((t >> 14) & 0b1)
}

// LayoutID returns the tile's numeric resource layout ID (1-12).
func (t Tile) LayoutID() uint64 {
	return (uint64(t) >> 6) & 0b1111
}

// LayoutStr returns the tile's human-readable resource layout string, e.g.
// "3-3-3-9". Returns "" if LayoutID does not match a known layout.
func (t Tile) LayoutStr() string {
	return tileLayouts[t.LayoutID()]
}

// DisplayLayout returns the tile's numeric visual display layout ID (1-9).
func (t Tile) DisplayLayout() uint64 {
	return (uint64(t) >> 10) & 0b1111
}

// Boost1 returns the tile's first resource boost.
func (t Tile) Boost1() Boost {
	return Boost(t & 0b111)
}

// Boost2 returns the tile's second resource boost.
func (t Tile) Boost2() Boost {
	return Boost((t >> 3) & 0b111)
}

// String returns a human-readable representation of the tile, decoding all
// packed fields, e.g. "Tile[Type=Village, Layout=3 (4-4-4-6),
// DisplayLayout=2, Boosts=None & None]".
func (t Tile) String() string {
	return fmt.Sprintf(
		"Tile[Type=%s, Layout=%d (%s), DisplayLayout=%d, Boosts=%s & %s]",
		t.Type(), t.LayoutID(), t.LayoutStr(), t.DisplayLayout(), t.Boost1(), t.Boost2(),
	)
}

// String returns a human-readable name for the tile type.
func (tt TileType) String() string {
	switch tt {
	case Village:
		return "Village"
	case Oasis:
		return "Oasis"
	default:
		return "Unknown"
	}
}

// String returns a human-readable name for the boost type.
func (b Boost) String() string {
	switch b {
	case BoostNone:
		return "None"
	case BoostWood:
		return "Wood"
	case BoostClay:
		return "Clay"
	case BoostIron:
		return "Iron"
	case BoostCrop:
		return "Crop"
	default:
		return "Unknown"
	}
}
