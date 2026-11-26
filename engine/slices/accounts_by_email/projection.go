package accounts_by_email

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/infra"
	"strings"
	"sync/atomic"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var checkpointVersion atomic.Uint64

type accountInfo struct {
	username string
	verified bool
}

type accountKey struct {
	worldId uuid.UUID
	email   string
}

// accountsByEmail indexes accounts by (worldID, lowercased email) so a
// trusted external identity (e.g. Discord OAuth, which already re-verifies
// email ownership) can resolve an existing account's username without a
// password. worldID -> email -> info.
var accountsByEmail = make(map[accountKey]accountInfo)

type Projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &Projector{}
	return cqrs.NewEventGroupProcessor(
		infra.OnEventWithCheckpoint(p.onUserAccountCreated, &checkpointVersion),
		infra.OnEventWithCheckpoint(p.onUserAccountVerified, &checkpointVersion),
	)
}

func (p *Projector) onUserAccountCreated(ctx context.Context, event *events.UserAccountCreated) error {

	key := accountKey{
		worldId: event.WorldID,
		email:   strings.ToLower(event.Email),
	}

	accountsByEmail[key] = accountInfo{username: event.Username}
	return nil
}

func (p *Projector) onUserAccountVerified(ctx context.Context, event *events.UserAccountVerified) error {
	for email, info := range accountsByEmail {
		if info.username == event.Username && email.worldId == event.WorldID {
			info.verified = true
			accountsByEmail[email] = info
			break
		}
	}
	return nil
}
