package preffered_quadrant

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var preference map[uuid.UUID]map[string]support.Quadrant

type projector struct {
	store cqrs.EventStore
}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.OnWorldCreated),
		cqrs.OnEvent(p.OnUserAccountCreated),
	)
}

func (p *projector) OnWorldCreated(ctx context.Context, event *events.WorldCreated) error {
	preference[event.WorldID] = make(map[string]support.Quadrant)
	return nil
}

func (p *projector) OnUserAccountCreated(ctx context.Context, event *events.UserAccountCreated) error {
	preference[event.WorldID][event.Username] = event.Quadrant
	return nil

}
