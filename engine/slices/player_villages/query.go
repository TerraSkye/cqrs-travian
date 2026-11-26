package player_villages

import (
	"context"
	"cqrs-travian/infra"

	"github.com/google/uuid"
)

// Query asks for a player's villages.
type Query struct {
	PlayerID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.PlayerID.String()) }

type ReadModel struct {
	Data []Village
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	return &ReadModel{Data: append([]Village(nil), villages[query.PlayerID]...)}, nil
}
