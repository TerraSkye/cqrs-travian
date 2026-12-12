package plus_features

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

// ProjectionName names the projection that keeps this read model up to date.
const ProjectionName = "plus_features"

// Features is what a player has activated: for each feature the tick it
// runs until, and the world's tick as the read model last saw it.
type Features struct {
	WorldID     uuid.UUID
	PlayerID    uuid.UUID
	Until       map[support.PlusFeature]int64
	CurrentTick int64
}

// Active reports whether the feature runs at the current tick.
func (f Features) Active(feature support.PlusFeature) bool {
	return f.Until[feature] > f.CurrentTick
}

// TicksLeft is how many ticks the feature still runs, 0 when it does not.
func (f Features) TicksLeft(feature support.PlusFeature) int64 {
	if left := f.Until[feature] - f.CurrentTick; left > 0 {
		return left
	}
	return 0
}

// ProductionBonus is the percentage each resource's production is raised
// by at the current tick, in the order of support.Resources: 25 for an
// active bonus, 0 otherwise. The economy's rate multiplies by it.
func (f Features) ProductionBonus() [4]int {
	var bonus [4]int
	for _, feature := range support.PlusFeatures {
		if i := feature.Resource(); i >= 0 && f.Active(feature) {
			bonus[i] = support.PlusProductionBonusPercent
		}
	}
	return bonus
}

var (
	mu      sync.RWMutex
	players = make(map[uuid.UUID]*Features)
	ticks   = make(map[uuid.UUID]int64) // world → current tick
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onPlusAccountActivated),
		cqrs.OnEvent(p.onTick),
		cqrs.OnEvent(p.onWorldEnded),
	)
}

// NewProjection describes the projection for the runner, with the Reset
// the dashboard's rebuild needs.
func NewProjection() projection.Definition {
	processor := NewProjector()
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: Reset}
}

// Reset empties the read model so the projection can be rebuilt from the log.
func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	players = make(map[uuid.UUID]*Features)
	ticks = make(map[uuid.UUID]int64)
	return nil
}

func (p *projector) onPlusAccountActivated(_ context.Context, event *events.PlusAccountActivated) error {
	mu.Lock()
	defer mu.Unlock()
	f, ok := players[event.PlayerID]
	if !ok {
		f = &Features{WorldID: event.WorldID, PlayerID: event.PlayerID, Until: make(map[support.PlusFeature]int64)}
		players[event.PlayerID] = f
	}
	feature := event.Feature
	if feature == "" {
		feature = support.PlusAccount
	}
	f.Until[feature] = event.ExpiresTick
	return nil
}

func (p *projector) onTick(_ context.Context, event *events.Tick) error {
	mu.Lock()
	defer mu.Unlock()
	ticks[event.WorldID] = event.TickCount
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	for id, f := range players {
		if f.WorldID == event.WorldID {
			delete(players, id)
		}
	}
	delete(ticks, event.WorldID)
	return nil
}

// Query asks for a player's Plus features.
type Query struct {
	PlayerID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.PlayerID.String()) }

// ReadModel is a copy of the player's features at the time of the query. A
// player who never activated anything has none, not an error.
type ReadModel struct {
	Data Features
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	f, ok := players[query.PlayerID]
	if !ok {
		return &ReadModel{Data: Features{PlayerID: query.PlayerID, Until: map[support.PlusFeature]int64{}}}, nil
	}
	copied := *f
	copied.Until = make(map[support.PlusFeature]int64, len(f.Until))
	for k, v := range f.Until {
		copied.Until[k] = v
	}
	copied.CurrentTick = ticks[f.WorldID]
	return &ReadModel{Data: copied}, nil
}
