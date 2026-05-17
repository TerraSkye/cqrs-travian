package join_verified_users

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/join_world"
	preffered_quadrant "cqrs-travian/engine/slices/preferred_quadrant"
	"cqrs-travian/engine/slices/spawnable_tiles_collection"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

type statelessAutomation struct {
	bus               cqrs.Dispatcher
	availableTiles    cqrs.QueryGateway[spawnable_tiles_collection.Query, spawnable_tiles_collection.ReadModel]
	prefferedQuadrant cqrs.QueryGateway[preffered_quadrant.Query, preffered_quadrant.ReadModel]
}

func NewProjector(bus cqrs.Dispatcher, queryBus *cqrs.QueryBus) *cqrs.EventGroupProcessor {
	p := &statelessAutomation{
		bus:               bus,
		availableTiles:    cqrs.NewQueryGateway[spawnable_tiles_collection.Query, spawnable_tiles_collection.ReadModel](queryBus),
		prefferedQuadrant: cqrs.NewQueryGateway[preffered_quadrant.Query, preffered_quadrant.ReadModel](queryBus),
	}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.OnUserAccountVerified),
	)
}

func (p *statelessAutomation) OnUserAccountVerified(ctx context.Context, event *events.UserAccountVerified) error {

	quadrant, err := p.prefferedQuadrant(ctx, preffered_quadrant.Query{
		Username: event.Username,
	})

	if err != nil {
		return err
	}

	Coordinates, err := p.availableTiles(ctx, spawnable_tiles_collection.Query{Quadrant: quadrant.Data})

	if err != nil {
		return err
	}

	_, err = p.bus.Dispatch(ctx, join_world.Command{
		WorldID:    event.WorldID,
		PlayerID:   uuid.New(),
		Username:   event.Username,
		Coordinate: Coordinates.Data[0],
	})

	return err
}
