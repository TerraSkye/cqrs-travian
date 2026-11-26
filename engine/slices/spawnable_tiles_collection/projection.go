package spawnable_tiles_collection

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"github.com/google/uuid"
	"math"
	"math/rand"
	"sync"

	cqrs "github.com/terraskye/eventsourcing"
)

const (
	AllowedLayoutID = 3 // "4-4-4-6" layout

	// SecondsPerExpansion is the game time before the time-floor radius
	// grows by one step: five hours, as when a tick was an hour. A tick is
	// support.SecondsPerTick game seconds.
	SecondsPerExpansion = 5 * 3600
	WorldSpeed          = 1.0 // radius growth rate multiplier

	MinSpawnRadius = 1 // minimum spawn ring radius at game start

	// HeadroomFactor controls how much empty edge sits beyond current
	// occupancy so new players don't land immediately adjacent to the
	// last-placed player (verified T3.6 occupancy-driven expansion).
	HeadroomFactor = 1.3
)

// ProjectionName names the projection that keeps this read model up to date.
const ProjectionName = "spawnable_tiles_collection"

var (
	mu          sync.Mutex
	worldID     uuid.UUID
	karte       *world.World
	worldMap    world.Map
	currentTick int64

	// spawnTileDensity is the fraction of all map tiles that are 4-4-4-6
	// village tiles, computed once from the generated map on WorldCreated.
	spawnTileDensity float64

	// availableTiles holds every unclaimed 4-4-4-6 tile, partitioned by
	// quadrant so join_world can prefer a player's chosen sector without
	// re-scanning the full map.
	availableTiles map[world.Quadrant]map[world.Coordinate]bool

	// occupiedCount is the number of 4-4-4-6 tiles claimed so far — drives
	// the occupancy-based spawn ring (see recalculateRadius).
	occupiedCount int

	radiusMinSq int64
	radiusMaxSq int64
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.OnWorldCreated),
		cqrs.OnEvent(p.onPlayerJoinedWorld),
		cqrs.OnEvent(p.onVillageCreated),
		cqrs.OnEvent(p.onVillageFounded),
		cqrs.OnEvent(p.onVillageDestroyed),
		cqrs.OnEvent(p.OnTick),
	)
}

// OnWorldCreated builds the world from seed/size and marks every 4-4-4-6
// (layout 3) village tile as spawnable.
func (p *projector) OnWorldCreated(ctx context.Context, event *events.WorldCreated) error {
	mu.Lock()
	defer mu.Unlock()

	worldID = event.WorldID
	karte = world.NewWorld(2*event.MapSize + 1)
	worldMap = world.Generate(karte, rand.NewSource(event.Seed))
	currentTick = 0
	occupiedCount = 0
	availableTiles = map[world.Quadrant]map[world.Coordinate]bool{
		world.QuadrantNW: {},
		world.QuadrantNE: {},
		world.QuadrantSW: {},
		world.QuadrantSE: {},
	}

	half := karte.Size() / 2
	var totalTiles, spawnTiles int64

	for x := -half; x <= half; x++ {
		for y := -half; y <= half; y++ {
			coord, err := karte.GetCoordinate(x, y)
			if err != nil {
				continue
			}
			tile, err := worldMap.ViewTile(coord)
			if err != nil {
				continue
			}

			totalTiles++
			if tile.Type() != world.Village || tile.LayoutID() != AllowedLayoutID {
				continue
			}

			spawnTiles++
			availableTiles[coord.Quadrant()][coord] = true
		}
	}

	if totalTiles > 0 {
		spawnTileDensity = float64(spawnTiles) / float64(totalTiles)
	}

	recalculateRadius()
	return nil
}

// claimTile removes a coordinate from the spawnable set. Idempotent: claiming
// a tile that is already gone (or was never spawnable) is a no-op. Must be
// called with mu held.
func claimTile(coord world.Coordinate) {
	tiles, ok := availableTiles[coord.Quadrant()]
	if !ok {
		return
	}
	if _, wasAvailable := tiles[coord]; !wasAvailable {
		return
	}
	delete(tiles, coord)
	occupiedCount++
	recalculateRadius()
}

// onPlayerJoinedWorld claims the player's starting tile as soon as join_world
// reserves it; the VillageCreated that follows for the same coordinate claims
// it again, which is idempotent.
func (p *projector) onPlayerJoinedWorld(ctx context.Context, event *events.PlayerJoinedWorld) error {
	mu.Lock()
	defer mu.Unlock()
	claimTile(event.Coordinate)
	return nil
}

func (p *projector) onVillageCreated(ctx context.Context, event *events.VillageCreated) error {
	mu.Lock()
	defer mu.Unlock()
	claimTile(event.Coordinate)
	return nil
}

func (p *projector) onVillageFounded(ctx context.Context, event *events.VillageFounded) error {
	mu.Lock()
	defer mu.Unlock()
	claimTile(event.Coordinate)
	return nil
}

func (p *projector) onVillageDestroyed(ctx context.Context, event *events.VillageDestroyed) error {
	// VillageDestroyed has no coordinate; the tile cannot be restored to the
	// available set without it.
	return nil
}

func (p *projector) OnTick(ctx context.Context, event *events.Tick) error {
	mu.Lock()
	defer mu.Unlock()
	// The read model holds one world: the last created. Other worlds'
	// ticks must not move its ring.
	if event.WorldID != worldID {
		return nil
	}
	currentTick = event.TickCount
	recalculateRadius()
	return nil
}

// recalculateRadius implements the verified T3.6 spawn ring: the settled
// area's edge grows as spawn tiles fill up (occupancy-driven), NOT purely on
// a wall-clock/tick timer. Time-based expansion is kept only as a floor so a
// brand-new, empty server still has a sensible starting ring instead of
// everyone stacking on the innermost tiles at tick 0.
//
//	occupancyRadius = sqrt(occupiedCount / (π × spawnTileDensity)) × HeadroomFactor
//	timeRadius      = (ticksElapsed / TicksPerExpansion) × WorldSpeed
//	effectiveRadius = max(timeRadius, occupancyRadius, MinSpawnRadius)
//	radiusMin       = 2 × effectiveRadius
//	radiusMax       = 4 × effectiveRadius
//
// Both occupiedCount and currentTick are purely event-derived, so this stays
// fully deterministic/replayable. Must be called with mu held.
func recalculateRadius() {
	if karte == nil {
		return
	}

	timeRadius := float64(currentTick*support.SecondsPerTick) / float64(SecondsPerExpansion) * WorldSpeed

	var occupancyRadius float64
	if spawnTileDensity > 0 {
		occupancyRadius = math.Sqrt(float64(occupiedCount)/(math.Pi*spawnTileDensity)) * HeadroomFactor
	}

	effectiveRadius := math.Max(timeRadius, math.Max(occupancyRadius, float64(MinSpawnRadius)))

	radiusMin := 2 * effectiveRadius
	radiusMax := 4 * effectiveRadius

	radiusMinSq = int64(math.Floor(radiusMin * radiusMin))
	radiusMaxSq = int64(math.Floor(radiusMax * radiusMax))

	maxRadiusSq := int64(karte.Size() * karte.Size())
	if radiusMinSq > maxRadiusSq {
		radiusMinSq = maxRadiusSq
	}
	if radiusMaxSq > maxRadiusSq {
		radiusMaxSq = maxRadiusSq
	}
}

// Reset empties the read model so the projection can be rebuilt from the
// log: WorldCreated fills it again.
func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	worldID = uuid.Nil
	karte = nil
	worldMap = nil
	currentTick = 0
	spawnTileDensity = 0
	availableTiles = nil
	occupiedCount = 0
	radiusMinSq = 0
	radiusMaxSq = 0
	return nil
}
