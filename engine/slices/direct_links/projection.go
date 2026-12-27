// Package direct_links is the read model of the players' direct links
// (DirectLinksSaved): the links table beside the content (links.tpl) and
// the rows the spieler.php?s=2 form starts from.
package direct_links

import (
	"context"
	"slices"
	"sync"

	"cqrs-travian/engine/events"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "direct_links"

type list struct {
	world uuid.UUID
	links []events.DirectLink
}

var (
	mu      sync.RWMutex
	players = make(map[uuid.UUID]list)
)

func NewProjector() *cqrs.EventGroupProcessor {
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(func(_ context.Context, e *events.DirectLinksSaved) error {
			mu.Lock()
			defer mu.Unlock()
			if len(e.Links) == 0 {
				delete(players, e.PlayerID)
				return nil
			}
			players[e.PlayerID] = list{world: e.WorldID, links: slices.Clone(e.Links)}
			return nil
		}),
		cqrs.OnEvent(func(_ context.Context, e *events.WorldEnded) error {
			mu.Lock()
			defer mu.Unlock()
			for id, l := range players {
				if l.world == e.WorldID {
					delete(players, id)
				}
			}
			return nil
		}),
	)
}

func NewProjection() projection.Definition {
	processor := NewProjector()
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: Reset}
}

func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	players = make(map[uuid.UUID]list)
	return nil
}

// Query asks for a player's direct links.
type Query struct {
	PlayerID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.PlayerID.String()) }

// ReadModel is the player's links by position; none for a player who
// never saved any.
type ReadModel struct {
	Data []events.DirectLink
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	return &ReadModel{Data: slices.Clone(players[query.PlayerID].links)}, nil
}
