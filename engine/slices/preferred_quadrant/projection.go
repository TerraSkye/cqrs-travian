package preffered_quadrant

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/world"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// ProjectionName names the projection that keeps this read model up to date.
const ProjectionName = "preffered_quadrant"

var (
	mu         sync.RWMutex
	preference = make(map[key]world.Quadrant)
)

type projector struct {
	store cqrs.EventStore
}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.OnUserAccountCreated),
		cqrs.OnEvent(p.OnPlayerJoinedWorld),
	)
}

func (p *projector) OnUserAccountCreated(ctx context.Context, event *events.UserAccountCreated) error {
	mu.Lock()
	defer mu.Unlock()
	k := key{event.WorldID, event.Username}
	preference[k] = event.Quadrant
	return nil
}

func (p *projector) OnPlayerJoinedWorld(ctx context.Context, event *events.PlayerJoinedWorld) error {
	mu.Lock()
	defer mu.Unlock()
	k := key{event.WorldID, event.Username}

	delete(preference, k)
	return nil
}

type key struct {
	worldId  uuid.UUID
	username string
}

// Reset empties the read model so the projection can be rebuilt from the log.
func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	preference = make(map[key]world.Quadrant)
	return nil
}
