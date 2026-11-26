package village_overview

import (
	"context"
	"cqrs-travian/infra"
	"errors"

	"github.com/google/uuid"
)

// ErrVillageNotFound is returned for a village the read model does not know.
var ErrVillageNotFound = errors.New("village not found")

// Query asks for one village.
type Query struct {
	VillageID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.VillageID.String()) }

// ReadModel is a copy of the village at the time of the query.
type ReadModel struct {
	Data *Village
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}

	mu.RLock()
	defer mu.RUnlock()
	v, ok := villages[query.VillageID]
	if !ok {
		return nil, ErrVillageNotFound
	}
	copied := *v
	copied.Queue = append([]QueueItem(nil), v.Queue...)
	return &ReadModel{Data: &copied}, nil
}
