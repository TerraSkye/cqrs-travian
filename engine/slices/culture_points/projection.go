package culture_points

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/players_due_culture"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"errors"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "culture_points"

type village struct {
	playerID uuid.UUID
	types    [41]support.BuildingType
	levels   [41]int
}

var (
	mu       sync.RWMutex
	totals   = make(map[uuid.UUID]int64)     // player → points earned
	villages = make(map[uuid.UUID]*village)  // village → buildings
	speeds   = make(map[uuid.UUID]int)       // world → speed
	worlds   = make(map[uuid.UUID]uuid.UUID) // player → world
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onWorldCreated),
		cqrs.OnEvent(p.onVillageCreated),
		cqrs.OnEvent(p.onBuildingCompleted),
		cqrs.OnEvent(p.onBuildingDemolished),
		cqrs.OnEvent(p.onBuildingDestroyed),
		cqrs.OnEvent(p.onCulturePointsEarned),
		cqrs.OnEvent(p.onCelebrationCompleted),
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
	totals = make(map[uuid.UUID]int64)
	villages = make(map[uuid.UUID]*village)
	speeds = make(map[uuid.UUID]int)
	worlds = make(map[uuid.UUID]uuid.UUID)
	return nil
}

func (p *projector) onWorldCreated(_ context.Context, event *events.WorldCreated) error {
	mu.Lock()
	defer mu.Unlock()
	speeds[event.WorldID] = max(event.SpeedMultiplier, 1)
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
	worlds[event.PlayerID] = event.WorldID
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

func (p *projector) onCulturePointsEarned(_ context.Context, event *events.CulturePointsEarned) error {
	mu.Lock()
	defer mu.Unlock()
	totals[event.PlayerID] += event.Amount
	return nil
}

func (p *projector) onCelebrationCompleted(_ context.Context, event *events.CelebrationCompleted) error {
	mu.Lock()
	defer mu.Unlock()
	totals[event.PlayerID] += event.CulturePoints
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	for player, w := range worlds {
		if w == event.WorldID {
			delete(totals, player)
			delete(worlds, player)
		}
	}
	for id, v := range villages {
		if worlds[v.playerID] == uuid.Nil {
			delete(villages, id)
		}
	}
	delete(speeds, event.WorldID)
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
	w, ok := worlds[query.PlayerID]
	if !ok {
		return nil, ErrUnknownPlayer
	}
	var perDay int64
	for _, v := range villages {
		if v.playerID == query.PlayerID {
			perDay += players_due_culture.CulturePointsPerDay(v.types, v.levels)
		}
	}
	return &ReadModel{Total: totals[query.PlayerID], PerDay: perDay * int64(max(speeds[w], 1))}, nil
}
