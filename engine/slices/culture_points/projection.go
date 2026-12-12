package culture_points

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"errors"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "culture_points"

// SecondsPerDay is the day the rates are per.
const SecondsPerDay = 86400

type village struct {
	playerID uuid.UUID
	types    [41]support.BuildingType
	levels   [41]int
}

// account is a player's points: the point-seconds their villages earned
// up to lastTick at the rate then in force, plus the celebrations.
type account struct {
	worldID      uuid.UUID
	pointSeconds int64
	bonus        int64
	lastTick     int64
}

var (
	mu       sync.RWMutex
	accounts = make(map[uuid.UUID]*account)
	villages = make(map[uuid.UUID]*village)
	speeds   = make(map[uuid.UUID]int)
	ticks    = make(map[uuid.UUID]int64) // world → current tick
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onWorldCreated),
		cqrs.OnEvent(p.onPlayerJoinedWorld),
		cqrs.OnEvent(p.onVillageCreated),
		cqrs.OnEvent(p.onVillageConquered),
		cqrs.OnEvent(p.onBuildingCompleted),
		cqrs.OnEvent(p.onBuildingDemolished),
		cqrs.OnEvent(p.onBuildingDestroyed),
		cqrs.OnEvent(p.onCelebrationCompleted),
		cqrs.OnEvent(p.onTick),
		cqrs.OnEvent(p.onWorldEnded),
	)
}

func NewProjection() projection.Definition {
	processor := NewProjector()
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: Reset}
}

func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	accounts = make(map[uuid.UUID]*account)
	villages = make(map[uuid.UUID]*village)
	speeds = make(map[uuid.UUID]int)
	ticks = make(map[uuid.UUID]int64)
	return nil
}

// CulturePointsPerDay is what a village's buildings earn per day, from
// their types and levels (Building::recountCP).
func CulturePointsPerDay(types [41]support.BuildingType, levels [41]int) int64 {
	var cp int64
	for slot := 1; slot <= 40; slot++ {
		if types[slot] != 0 {
			cp += int64(support.CulturePointsPerDay(types[slot], levels[slot]))
		}
	}
	return cp
}

// rate is what a player's villages earn per day at the world's speed; the
// caller holds mu.
func rate(playerID uuid.UUID) int64 {
	var cp int64
	for _, v := range villages {
		if v.playerID == playerID {
			cp += CulturePointsPerDay(v.types, v.levels)
		}
	}
	a, ok := accounts[playerID]
	if !ok {
		return cp
	}
	return cp * int64(max(speeds[a.worldID], 1))
}

func (p *projector) onWorldCreated(_ context.Context, event *events.WorldCreated) error {
	mu.Lock()
	defer mu.Unlock()
	speeds[event.WorldID] = max(event.SpeedMultiplier, 1)
	return nil
}

func (p *projector) onPlayerJoinedWorld(_ context.Context, event *events.PlayerJoinedWorld) error {
	mu.Lock()
	defer mu.Unlock()
	if _, ok := accounts[event.PlayerID]; !ok {
		accounts[event.PlayerID] = &account{worldID: event.WorldID, lastTick: ticks[event.WorldID]}
	}
	return nil
}

func (p *projector) onVillageCreated(_ context.Context, event *events.VillageCreated) error {
	mu.Lock()
	defer mu.Unlock()
	v := &village{playerID: event.PlayerID}
	for i, t := range event.ResourceFieldLayout {
		v.types[i+1] = t
	}
	villages[event.VillageID] = v
	if _, ok := accounts[event.PlayerID]; !ok {
		accounts[event.PlayerID] = &account{worldID: event.WorldID, lastTick: ticks[event.WorldID]}
	}
	return nil
}

// onVillageConquered moves the village's buildings to the new owner's
// rate from the next tick on; what the previous owner earned up to the
// last tick stays theirs.
func (p *projector) onVillageConquered(_ context.Context, event *events.VillageConquered) error {
	mu.Lock()
	defer mu.Unlock()
	if v, ok := villages[event.VillageID]; ok {
		v.playerID = event.NewOwnerID
	}
	if _, ok := accounts[event.NewOwnerID]; !ok {
		accounts[event.NewOwnerID] = &account{worldID: event.WorldID, lastTick: ticks[event.WorldID]}
	}
	return nil
}

func (p *projector) onBuildingCompleted(_ context.Context, event *events.BuildingCompleted) error {
	setLevel(event.VillageID, event.Slot, event.BuildingType, event.NewLevel)
	return nil
}

func (p *projector) onBuildingDemolished(_ context.Context, event *events.BuildingDemolished) error {
	setLevel(event.VillageID, event.Slot, event.BuildingType, event.ToLevel)
	return nil
}

func (p *projector) onBuildingDestroyed(_ context.Context, event *events.BuildingDestroyed) error {
	setLevel(event.VillageID, event.Slot, event.BuildingType, event.ToLevel)
	return nil
}

func setLevel(villageID uuid.UUID, slot int, buildingType support.BuildingType, level int) {
	if slot < 1 || slot > 40 {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	v, ok := villages[villageID]
	if !ok {
		return
	}
	v.types[slot] = buildingType
	v.levels[slot] = level
	if level == 0 && slot > 18 {
		v.types[slot] = 0
	}
}

func (p *projector) onCelebrationCompleted(_ context.Context, event *events.CelebrationCompleted) error {
	mu.Lock()
	defer mu.Unlock()
	if a, ok := accounts[event.PlayerID]; ok {
		a.bonus += event.CulturePoints
	}
	return nil
}

// onTick accrues what every player of the world earned since the last
// tick: the rate is read before the buildings completed in between change
// it, which is what the original's ten-minute recount did too.
func (p *projector) onTick(_ context.Context, event *events.Tick) error {
	mu.Lock()
	defer mu.Unlock()
	ticks[event.WorldID] = event.TickCount
	for id, a := range accounts {
		if a.worldID != event.WorldID {
			continue
		}
		if elapsed := event.TickCount - a.lastTick; elapsed > 0 {
			a.pointSeconds += rate(id) * elapsed * support.SecondsPerTick
		}
		a.lastTick = event.TickCount
	}
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	for id, a := range accounts {
		if a.worldID == event.WorldID {
			delete(accounts, id)
		}
	}
	for id, v := range villages {
		if _, ok := accounts[v.playerID]; !ok {
			delete(villages, id)
		}
	}
	delete(speeds, event.WorldID)
	delete(ticks, event.WorldID)
	return nil
}

// Query asks for a player's culture points.
type Query struct {
	PlayerID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.PlayerID.String()) }

// ReadModel is a player's culture points: the total earned and what their
// villages earn per day at the world's speed.
type ReadModel struct {
	Total  int64
	PerDay int64
}

var ErrUnknownPlayer = errors.New("player not found")

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	a, ok := accounts[query.PlayerID]
	if !ok {
		return nil, ErrUnknownPlayer
	}
	return &ReadModel{Total: a.pointSeconds/SecondsPerDay + a.bonus, PerDay: rate(query.PlayerID)}, nil
}
