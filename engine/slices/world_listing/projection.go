package world_listing

import (
	"context"
	"cqrs-travian/engine/events"
	"slices"
	"sync"

	cqrs "github.com/terraskye/eventsourcing"
)

var (
	mu     sync.RWMutex
	worlds = make([]World, 0)
)

// ProjectionName names the projection that keeps this read model up to date.
const ProjectionName = "world_listings"

type projector struct {
	store cqrs.EventStore
}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.OnWorldCreated),
		cqrs.OnEvent(p.onUserAccountCreated),
		cqrs.OnEvent(p.onWorldEnded),
	)
}

func (p *projector) OnWorldCreated(ctx context.Context, event *events.WorldCreated) error {
	mu.Lock()
	defer mu.Unlock()
	worlds = append(worlds, World{
		Id:          event.WorldID,
		Name:        event.Name,
		Speed:       event.SpeedMultiplier,
		PlayerCount: 0,
	})
	return nil
}

func (p *projector) onUserAccountCreated(ctx context.Context, event *events.UserAccountVerified) error {
	mu.Lock()
	defer mu.Unlock()
	for i, world := range worlds {
		if world.Id == event.WorldID {
			worlds[i].PlayerCount++
		}
	}
	return nil
}

func (p *projector) onWorldEnded(ctx context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	idx := slices.IndexFunc(worlds, func(w World) bool { return w.Id == event.WorldID })
	if idx != -1 {
		worlds = append(worlds[:idx], worlds[idx+1:]...)
	}
	return nil
}

// Reset empties the read model so the projection can be rebuilt from the log.
func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	worlds = make([]World, 0)
	return nil
}
