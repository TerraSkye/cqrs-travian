package spawnable_tiles_collection

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/world"
	"math"
	"math/rand"

	cqrs "github.com/terraskye/eventsourcing"
)

const (
	AllowedLayoutID = 3 // "4-4-4-6" layout
	// Spawn radius configuration
	TicksPerExpansion = 5   // How many ticks before radius grows
	WorldSpeed        = 1.0 // Multiplier for radius growth rate
	MinSpawnRadius    = 1   // Minimum spawn radius (for game start)
)

var (
	karte          world.World
	seed           rand.Source
	radiusMinSq    int64
	radiusMaxSq    int64
	availableTiles map[world.Quadrant]map[world.Coordinate]bool // coord -> occupied
)

type projector struct {
	store cqrs.EventStore
}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.OnWorldCreated),
		cqrs.OnEvent(p.OnTick),
		cqrs.OnEvent(p.OnTick),
	)
}

func (p *projector) OnWorldCreated(ctx context.Context, event *events.WorldCreated) error {
	seed = rand.NewSource(event.Seed)
	karte = world.NewWorld(rand.NewSource(event.Seed), event.MapSize)

	return nil
}

func (p *projector) onPlayerJoinedWorld(ctx context.Context, event *events.PlayerJoinedWorld) error {
	availableTiles[event.Coordinate.Quadrant()][event.Coordinate] = true

	return nil
}

func (p *projector) onVillageCreated(ctx context.Context, event *events.VillageCreated) error {
	delete(availableTiles[event.Coordinate.Quadrant()], event.Coordinate)
	return nil
}

func (p *projector) onVillageFounded(ctx context.Context, event *events.VillageFounded) error {
	delete(availableTiles[event.Coordinate.Quadrant()], event.Coordinate)
	return nil
}

func (p *projector) onVillageDestroyed(ctx context.Context, event *events.VillageDestroyed) error {
	delete(availableTiles[event.Coordinate.Quadrant()], event.Coordinate)
	// tile is freed up.
	return nil
}

// Formula:
//   - effectiveExpansion = ticksElapsed / TICKS_PER_EXPANSION * WORLD_SPEED
//   - radiusMin² = (2 * effectiveExpansion)²
//   - radiusMax² = (4 * effectiveExpansion)²
func (p *projector) OnTick(ctx context.Context, event *events.Tick) error {
	effectiveExpansion := float64(event.TickCount) / float64(TicksPerExpansion) * WorldSpeed

	radiusMin := 2 * effectiveExpansion
	radiusMax := 4 * effectiveExpansion

	// Ensure minimum spawn radius at game start
	if radiusMin < float64(MinSpawnRadius) {
		radiusMin = float64(MinSpawnRadius)
	}
	if radiusMax < float64(MinSpawnRadius*2) {
		radiusMax = float64(MinSpawnRadius * 2)
	}

	radiusMinSq = int64(math.Floor(radiusMin * radiusMin))
	radiusMaxSq = int64(math.Floor(radiusMax * radiusMax))

	// Clamp to world bounds
	maxRadiusSq := int64(karte.Size() * karte.Size())
	if radiusMinSq > maxRadiusSq {
		radiusMinSq = maxRadiusSq
	}
	if radiusMaxSq > maxRadiusSq {
		radiusMaxSq = maxRadiusSq
	}

	return nil

}
