package accounts_by_email

import (
	"context"
	xerr "cqrs-travian/errors"
	"strings"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// FindAccountByEmailQuery looks up an existing account by (world, email),
// used to decide whether a trusted external identity (Discord) should log
// in to an existing account or fall through to the signup flow.
type FindAccountByEmailQuery struct {
	WorldID uuid.UUID
	Email   string
}

func (q FindAccountByEmailQuery) ID() []byte {
	return []byte(q.WorldID.String() + ":" + strings.ToLower(q.Email))
}

type FindAccountByEmailReadModel struct {
	Found    bool
	Username string
	Verified bool
}

func HandleFindAccountByEmailQuery(ctx context.Context, query FindAccountByEmailQuery) (*FindAccountByEmailReadModel, error) {

	if global := cqrs.GlobalPositionFromContext(ctx); global != 0 && global < checkpointVersion.Load() {
		return nil, xerr.ErrNotCaughtUp
	}

	key := accountKey{
		worldId: query.WorldID,
		email:   strings.ToLower(query.Email),
	}

	info, ok := accountsByEmail[key]
	if !ok {
		return &FindAccountByEmailReadModel{Found: false}, nil
	}
	return &FindAccountByEmailReadModel{Found: true, Username: info.username, Verified: info.verified}, nil
}
