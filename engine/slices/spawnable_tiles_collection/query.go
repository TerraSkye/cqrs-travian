package spawnable_tiles_collection

import (
	"context"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
)

type Query struct {
	Quadrant support.Quadrant
}

func (q Query) ID() []byte {
	return []byte(q.Quadrant)
}

type ReadModel struct {
	Data []world.Coordinate
}

type QueryHandler struct {
}

func (q *QueryHandler) HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	return nil, nil
}
