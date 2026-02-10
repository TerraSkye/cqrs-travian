package join_verified_users

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/join_world"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

type statelessAutomation struct {
	bus cqrs.Dispatcher
}

func NewProjector(bus cqrs.Dispatcher) *cqrs.EventGroupProcessor {
	p := &statelessAutomation{
		bus: bus,
	}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.OnUserAccountVerifiedEvent),
	)
}

func (p *statelessAutomation) OnUserAccountVerifiedEvent(ctx context.Context, event *events.UserAccountVerifiedEvent) error {

	_, err := p.bus.Dispatch(ctx, join_world.Command{
		WorldID:  event.WorldID,
		PlayerID: uuid.New(),
		Username: event.Username,
	})

	return err
}
