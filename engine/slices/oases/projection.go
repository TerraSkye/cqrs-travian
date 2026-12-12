package oases

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/world"
	"errors"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "oases"

var ErrOasisNotFound = errors.New("oasis not found")

// Oasis is an unoccupied oasis as its stream left it, with the world's
// tick as the read model last saw it.
type Oasis struct {
	WorldID     uuid.UUID
	OasisID     uuid.UUID
	TileID      int
	Coordinate  world.Coordinate
	Layout      uint64
	Speed       int
	Animals     support.Troops // at AnimalsTick
	AnimalsTick int64
	Stock       support.Resources // at StockTick
	StockTick   int64
	Raids       int
	CurrentTick int64
}

// AnimalsNow is what holds the oasis at CurrentTick.
func (o *Oasis) AnimalsNow() support.Troops {
	return support.RegrownAnimals(o.Animals, o.Layout, support.RegrowthIntervals(o.CurrentTick-o.AnimalsTick))
}

// StockNow is what the oasis holds at CurrentTick.
func (o *Oasis) StockNow() support.Resources {
	return support.OasisStock(o.Stock, o.CurrentTick-o.StockTick, o.Speed)
}

var (
	mu    sync.RWMutex
	oases = make(map[uuid.UUID]*Oasis)
	ticks = make(map[uuid.UUID]int64)
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onOasisAnimalsSpawned),
		cqrs.OnEvent(p.onOasisRaided),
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
	oases = make(map[uuid.UUID]*Oasis)
	ticks = make(map[uuid.UUID]int64)
	return nil
}

func (p *projector) onOasisAnimalsSpawned(_ context.Context, event *events.OasisAnimalsSpawned) error {
	mu.Lock()
	defer mu.Unlock()
	oases[event.OasisID] = &Oasis{
		WorldID:     event.WorldID,
		OasisID:     event.OasisID,
		TileID:      event.TileID,
		Coordinate:  world.NewCoordinate(event.X, event.Y),
		Layout:      event.Layout,
		Speed:       max(event.Speed, 1),
		Animals:     clone(event.Animals),
		AnimalsTick: event.Tick,
		Stock:       support.Resources{support.OasisStartStock, support.OasisStartStock, support.OasisStartStock, support.OasisStartStock},
		StockTick:   event.Tick,
		CurrentTick: max(ticks[event.WorldID], event.Tick),
	}
	return nil
}

func (p *projector) onOasisRaided(_ context.Context, event *events.OasisRaided) error {
	mu.Lock()
	defer mu.Unlock()
	o, ok := oases[event.OasisID]
	if !ok {
		return nil
	}
	o.Animals = clone(event.Animals)
	o.AnimalsTick = event.Tick
	o.Stock = event.Stock
	o.StockTick = event.Tick
	o.Raids++
	return nil
}

func (p *projector) onTick(_ context.Context, event *events.Tick) error {
	mu.Lock()
	defer mu.Unlock()
	ticks[event.WorldID] = event.TickCount
	for _, o := range oases {
		if o.WorldID == event.WorldID {
			o.CurrentTick = event.TickCount
		}
	}
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	delete(ticks, event.WorldID)
	for id, o := range oases {
		if o.WorldID == event.WorldID {
			delete(oases, id)
		}
	}
	return nil
}

func clone(troops support.Troops) support.Troops {
	out := make(support.Troops, len(troops))
	for tt, n := range troops {
		if n > 0 {
			out[tt] = n
		}
	}
	return out
}

// Query asks for one oasis by its id (support.OasisID of its tile).
type Query struct {
	OasisID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.OasisID.String()) }

type ReadModel struct {
	Data *Oasis
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	o, ok := oases[query.OasisID]
	if !ok {
		return nil, ErrOasisNotFound
	}
	copied := *o
	copied.Animals = clone(o.Animals)
	return &ReadModel{Data: &copied}, nil
}
