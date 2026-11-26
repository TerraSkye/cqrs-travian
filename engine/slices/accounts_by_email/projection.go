package accounts_by_email

import (
	"context"
	"cqrs-travian/engine/events"
	"strings"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

// ProjectionName names the projection that keeps this read model up to date.
const ProjectionName = "accounts_by_email"

type accountInfo struct {
	username string
	verified bool
}

type accountKey struct {
	worldID uuid.UUID
	email   string
}

// accountsByEmail indexes accounts by (world, lowercased email) so a
// trusted external identity (e.g. Discord OAuth, which already re-verifies
// email ownership) can resolve an existing account's username without a
// password.
var (
	mu              sync.RWMutex
	accountsByEmail = make(map[accountKey]accountInfo)
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onUserAccountCreated),
		cqrs.OnEvent(p.onUserAccountVerified),
		cqrs.OnEvent(p.onWorldEnded),
	)
}

// NewProjection describes the projection for the runner, with the Reset
// the dashboard's rebuild needs.
func NewProjection() projection.Definition {
	processor := NewProjector()
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: Reset}
}

// Reset empties the read model so the projection can be rebuilt from the log.
func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	accountsByEmail = make(map[accountKey]accountInfo)
	return nil
}

func (p *projector) onUserAccountCreated(_ context.Context, event *events.UserAccountCreated) error {
	mu.Lock()
	defer mu.Unlock()
	accountsByEmail[accountKey{worldID: event.WorldID, email: strings.ToLower(event.Email)}] = accountInfo{username: event.Username}
	return nil
}

func (p *projector) onUserAccountVerified(_ context.Context, event *events.UserAccountVerified) error {
	mu.Lock()
	defer mu.Unlock()
	for key, info := range accountsByEmail {
		if key.worldID == event.WorldID && info.username == event.Username {
			info.verified = true
			accountsByEmail[key] = info
			break
		}
	}
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	for key := range accountsByEmail {
		if key.worldID == event.WorldID {
			delete(accountsByEmail, key)
		}
	}
	return nil
}
