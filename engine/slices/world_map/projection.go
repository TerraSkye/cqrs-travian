package world_map

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"math/rand"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// ProjectionName names the projection that keeps this read model up to date.
const ProjectionName = "world_map"

var worldMaps = make(map[uuid.UUID]*world.World, 0)

// villageInfo describes a village placed on the map, enough to render it on
// karte without a further lookup.
type villageInfo struct {
	VillageID uuid.UUID
	Name      string
	Owner     string // username, resolved via playerUsername
	Tribe     support.Tribe
	IsCapital bool
}

var (
	mu sync.Mutex

	// tileMaps holds the generated tile layout per world, keyed by WorldID.
	// Kept separately from worldMaps (World geometry) since Map additionally
	// needs the world's seed, which only WorldCreated carries.
	tileMaps = make(map[uuid.UUID]world.Map)

	// villages indexes placed villages by world and coordinate, fed by
	// VillageCreated/VillageFounded.
	villages = make(map[uuid.UUID]map[world.Coordinate]villageInfo)

	// playerUsername resolves a VillageCreated/VillageFounded PlayerID back
	// to a username (those events only carry PlayerID), fed by
	// PlayerJoinedWorld — which always comes before VillageCreated for the
	// same player: village_creation creates the village after join_world
	// records the join.
	playerUsername = make(map[uuid.UUID]string)

	// playerTribe resolves a PlayerID to their tribe, fed by PlayerJoinedWorld
	// — used for VillageFounded too, since that event doesn't carry Tribe.
	playerTribe = make(map[uuid.UUID]support.Tribe)

	// worldSettings keeps what the tile page and the oases need of
	// WorldCreated: the seed and the speed.
	worldSettings = make(map[uuid.UUID]settings)
)

type settings struct {
	seed  int64
	speed int
}

type projector struct {
	store cqrs.EventStore
}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.OnWorldCreated),
		cqrs.OnEvent(p.onWorldEnded),
		cqrs.OnEvent(p.onPlayerJoinedWorld),
		cqrs.OnEvent(p.onVillageCreated),
		cqrs.OnEvent(p.onVillageRenamed),
		cqrs.OnEvent(p.onVillageFounded),
		cqrs.OnEvent(p.onVillageConquered),
	)
}

// onVillageConquered shows the village under its new owner and tribe on
// the map and the tile page.
func (p *projector) onVillageConquered(ctx context.Context, event *events.VillageConquered) error {
	mu.Lock()
	defer mu.Unlock()
	byCoord, ok := villages[event.WorldID]
	if !ok {
		return nil
	}
	for coord, info := range byCoord {
		if info.VillageID == event.VillageID {
			info.Owner = playerUsername[event.NewOwnerID]
			info.Tribe = event.Tribe
			info.IsCapital = false
			byCoord[coord] = info
			return nil
		}
	}
	return nil
}

func (p *projector) OnWorldCreated(ctx context.Context, event *events.WorldCreated) error {
	mu.Lock()
	defer mu.Unlock()
	w := world.NewWorld(2*event.MapSize + 1)
	worldMaps[event.WorldID] = w
	tileMaps[event.WorldID] = world.Generate(w, rand.NewSource(event.Seed))
	villages[event.WorldID] = make(map[world.Coordinate]villageInfo)
	worldSettings[event.WorldID] = settings{seed: event.Seed, speed: max(event.SpeedMultiplier, 1)}
	return nil
}

func (p *projector) onWorldEnded(ctx context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	delete(worldMaps, event.WorldID)
	delete(tileMaps, event.WorldID)
	delete(villages, event.WorldID)
	delete(worldSettings, event.WorldID)
	return nil
}

func (p *projector) onPlayerJoinedWorld(ctx context.Context, event *events.PlayerJoinedWorld) error {
	mu.Lock()
	defer mu.Unlock()
	playerUsername[event.PlayerID] = event.Username
	playerTribe[event.PlayerID] = event.Tribe
	return nil
}

func (p *projector) onVillageCreated(ctx context.Context, event *events.VillageCreated) error {
	mu.Lock()
	defer mu.Unlock()
	byCoord, ok := villages[event.WorldID]
	if !ok {
		return nil
	}
	byCoord[event.Coordinate] = villageInfo{
		VillageID: event.VillageID,
		Name:      event.Name,
		Owner:     playerUsername[event.PlayerID],
		Tribe:     playerTribe[event.PlayerID],
		IsCapital: event.IsCapital,
	}
	return nil
}

func (p *projector) onVillageFounded(ctx context.Context, event *events.VillageFounded) error {
	mu.Lock()
	defer mu.Unlock()
	byCoord, ok := villages[event.WorldID]
	if !ok {
		return nil
	}
	byCoord[event.Coordinate] = villageInfo{
		VillageID: event.VillageID,
		Name:      event.Name,
		Owner:     playerUsername[event.PlayerID],
		Tribe:     playerTribe[event.PlayerID],
	}
	return nil
}

// Reset empties the read model so the projection can be rebuilt from the log.
func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	worldMaps = make(map[uuid.UUID]*world.World)
	tileMaps = make(map[uuid.UUID]world.Map)
	villages = make(map[uuid.UUID]map[world.Coordinate]villageInfo)
	playerUsername = make(map[uuid.UUID]string)
	playerTribe = make(map[uuid.UUID]support.Tribe)
	worldSettings = make(map[uuid.UUID]settings)
	return nil
}

func (p *projector) onVillageRenamed(_ context.Context, event *events.VillageRenamed) error {
	mu.Lock()
	defer mu.Unlock()
	for coord, v := range villages[event.WorldID] {
		if v.VillageID == event.VillageID {
			v.Name = event.NewName
			villages[event.WorldID][coord] = v
		}
	}
	return nil
}
