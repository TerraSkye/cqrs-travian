package preffered_quadrant

import (
	"context"
	"cqrs-travian/infra"
	"cqrs-travian/world"

	"github.com/google/uuid"
)

type Query struct {
	WorldID  uuid.UUID
	Username string
}

func (q Query) ID() []byte {
	return []byte(q.WorldID.String() + "|" + q.Username)
}

type ReadModel struct {
	Data world.Quadrant
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}

	mu.RLock()
	defer mu.RUnlock()
	readmodel := ReadModel{Data: world.QuadrantRandom}

	if worldPreferences, ok := preference[key{
		worldId:  query.WorldID,
		username: query.Username,
	}]; ok {
		readmodel.Data = worldPreferences
	}

	return &readmodel, nil

}
