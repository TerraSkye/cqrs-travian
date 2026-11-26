package join_verified_users

import (
	"context"
	"cqrs-travian/engine/slices/join_world"
	preffered_quadrant "cqrs-travian/engine/slices/preferred_quadrant"
	"cqrs-travian/engine/slices/spawnable_tiles_collection"
	"cqrs-travian/engine/slices/verified_users_to_join"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/infra"
	"fmt"
	"time"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus               cqrs.Dispatcher
	availableTiles    cqrs.QueryGateway[spawnable_tiles_collection.Query, *spawnable_tiles_collection.ReadModel]
	worldById         cqrs.QueryGateway[world_map.Query, *world_map.ReadModel]
	prefferedQuadrant cqrs.QueryGateway[preffered_quadrant.Query, *preffered_quadrant.ReadModel]
}

// NewAutomation works off list, running execute for every item it claims.
// execute reads other read models, so waitFor lists the projections behind
// them: the automation only works while they are live.
func NewAutomation(list *verified_users_to_join.TodoList, todoList automation.Dependency, waitFor []automation.Dependency, bus cqrs.Dispatcher, queryBus *cqrs.QueryBus) automation.Definition[infra.Todo[verified_users_to_join.User]] {
	p := &processor{
		bus:               bus,
		worldById:         cqrs.NewQueryGateway[world_map.Query, *world_map.ReadModel](queryBus),
		availableTiles:    cqrs.NewQueryGateway[spawnable_tiles_collection.Query, *spawnable_tiles_collection.ReadModel](queryBus),
		prefferedQuadrant: cqrs.NewQueryGateway[preffered_quadrant.Query, *preffered_quadrant.ReadModel](queryBus),
	}
	return automation.Definition[infra.Todo[verified_users_to_join.User]]{
		Name:       "join_verified_users",
		TodoList:   list,
		Projection: todoList,
		WaitFor:    waitFor,
		Work:       infra.Chained(p.execute),
		// A join that lost its tile to another player is tried again on a
		// fresh tile soon after.
		Lease: 5 * time.Second,
	}
}

// execute joins a user to their world, on a free tile in their preferred
// quadrant; the Multihunter gets the center of the map.
func (p *processor) execute(ctx context.Context, t infra.Todo[verified_users_to_join.User]) error {
	user := t.Item

	word, err := p.worldById(ctx, world_map.Query{WorldId: user.WorldID})

	if err != nil {
		return err
	}

	centerCoordinate, _ := word.Data.GetCoordinate(0, 0)

	if user.Username == "Multihunter" {
		_, err := p.bus.Dispatch(ctx, join_world.Command{
			WorldID:    user.WorldID,
			PlayerID:   uuid.New(),
			VillageID:  uuid.New(),
			Username:   user.Username,
			Coordinate: centerCoordinate,
		})

		return err
	}

	quadrant, err := p.prefferedQuadrant(ctx, preffered_quadrant.Query{
		Username: user.Username,
	})

	if err != nil {
		return err
	}

	Coordinates, err := p.availableTiles(ctx, spawnable_tiles_collection.Query{Quadrant: quadrant.Data})

	if err != nil {
		return err
	}

	if len(Coordinates.Data) == 0 {
		return fmt.Errorf("no quadrant coordinates found")
	}

	_, err = p.bus.Dispatch(ctx, join_world.Command{
		WorldID:    user.WorldID,
		PlayerID:   uuid.New(),
		VillageID:  uuid.New(),
		Username:   user.Username,
		Coordinate: Coordinates.Data[0],
	})

	return err
}
