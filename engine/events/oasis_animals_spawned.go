package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*OasisAnimalsSpawned)(nil)

func init() {
	cqrs.RegisterEvent(&OasisAnimalsSpawned{})
}

// OasisAnimalsSpawned starts an oasis's stream: the animals that hold the
// tile (rolled by whoever spawned it, from the world's seed and the tile),
// where it is, its layout (world.Tile LayoutID, the legacy oasistype) and
// the world's speed, at Tick. Its stock starts full
// (support.OasisStartStock) and both grow back from Tick as a
// calculation (support.RegrownAnimals, support.OasisStock).
type OasisAnimalsSpawned struct {
	WorldID uuid.UUID
	OasisID uuid.UUID
	Animals support.Troops
	TileID  int
	X, Y    int
	Layout  uint64
	Speed   int
	Tick    int64
}

func (e OasisAnimalsSpawned) EventType() string {
	return "OasisAnimalsSpawned"
}

func (e OasisAnimalsSpawned) AggregateID() string {
	return e.OasisID.String()
}
