package karte_detail

import (
	"context"
	"cqrs-travian/engine/slices/world_map"

	"github.com/go-kit/kit/endpoint"
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

type karteDetailRequest struct {
	worldID uuid.UUID
	tileID  int
}

type karteDetailResponse struct {
	WorldId  uuid.UUID
	Id       int
	Username string
	X        int
	Y        int
}

func makeGerKarteDetailById(bus *cqrs.QueryBus) endpoint.Endpoint {
	getWorld := cqrs.NewQueryGateway[world_map.Query, *world_map.ReadModel](bus)
	getCluster := cqrs.NewQueryGateway[world_map.ClusterQuery, *world_map.ClusterReadModel](bus)

	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(karteDetailRequest)

		world, err := getWorld(ctx, world_map.Query{WorldId: req.worldID})

		if err != nil {
			// world not found
			return nil, err
		}

		coordinate, err := world.Data.GetCoordinateById(req.tileID)

		if err != nil {
			return nil, err
		}

		cluster, err := getCluster(ctx, world_map.ClusterQuery{
			WorldID: req.worldID,
			X:       coordinate.X(),
			Y:       coordinate.Y(),
			Zoom:    1,
		})
		_ = getCluster
		_ = coordinate

		_ = cluster.Rows[0][0]
		if err != nil {
			return nil, err
		}

		return karteDetailResponse{
			WorldId:  req.worldID,
			Id:       req.tileID,
			Username: "",
			X:        coordinate.X(),
			Y:        coordinate.Y(),
		}, nil
	}
}
