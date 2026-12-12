package world_map

import (
	"context"
	"cqrs-travian/infra"
	"cqrs-travian/world"
	"errors"

	"github.com/google/uuid"
)

type Query struct {
	WorldId uuid.UUID
}

func (q Query) ID() []byte {
	return []byte(q.WorldId.String())
}

type ReadModel struct {
	Data *world.World
}

type World struct {
	Id          uuid.UUID
	Name        string
	Speed       int
	PlayerCount int64
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {

	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}

	mu.Lock()
	defer mu.Unlock()
	if activeWorld, ok := worldMaps[query.WorldId]; ok {
		return &ReadModel{activeWorld}, nil
	}
	return nil, errors.New("no active world")
}
