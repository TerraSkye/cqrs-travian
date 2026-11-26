package world_listing

import (
	"context"
	"cqrs-travian/infra"

	"github.com/google/uuid"
)

type Query struct{}

func (q Query) ID() []byte {
	return []byte("world-listing")
}

type ReadModel struct {
	Data []World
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
	return &ReadModel{
		Data: snapshot(),
	}, nil
}

// snapshot copies the list under the read lock, so a query never shares
// the slice the projection appends to.
func snapshot() []World {
	mu.RLock()
	defer mu.RUnlock()
	return append([]World(nil), worlds...)
}
