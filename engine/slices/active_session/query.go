package active_session

import (
	"context"
	"cqrs-travian/infra"
	"cqrs-travian/world"

	"github.com/google/uuid"
)

// GetSessionQuery resolves a session cookie's opaque SessionID to the
// WorldID/Username/ActiveVillageID it stands for. This is the only place
// those should ever come from server-side — never from client-supplied
// form/query values.
type GetSessionQuery struct {
	SessionID uuid.UUID
}

func (q GetSessionQuery) ID() []byte {
	return []byte(q.SessionID.String())
}

type SessionReadModel struct {
	Found           bool
	WorldID         uuid.UUID
	Username        string
	Coordinate      world.Coordinate
	ActiveVillageID uuid.UUID
}

func HandleGetSessionQuery(ctx context.Context, query GetSessionQuery) (*SessionReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()

	info, ok := sessions[query.SessionID]
	if !ok {
		return &SessionReadModel{Found: false}, nil
	}
	return &SessionReadModel{
		Found:           true,
		WorldID:         info.WorldID,
		Username:        info.Username,
		ActiveVillageID: info.ActiveVillageID,
	}, nil
}
