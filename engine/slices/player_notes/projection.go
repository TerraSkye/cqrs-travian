// Package player_notes is the read model of the players' notepads
// (PlayerNotesSaved): what the Plus "Notes" tab of the messages shows.
package player_notes

import (
	"context"
	"sync"

	"cqrs-travian/engine/events"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "player_notes"

type notes struct {
	world uuid.UUID
	text  string
}

var (
	mu      sync.RWMutex
	players = make(map[uuid.UUID]notes)
)

func NewProjector() *cqrs.EventGroupProcessor {
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(func(_ context.Context, e *events.PlayerNotesSaved) error {
			mu.Lock()
			defer mu.Unlock()
			players[e.PlayerID] = notes{world: e.WorldID, text: e.Text}
			return nil
		}),
		cqrs.OnEvent(func(_ context.Context, e *events.WorldEnded) error {
			mu.Lock()
			defer mu.Unlock()
			for id, n := range players {
				if n.world == e.WorldID {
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
	players = make(map[uuid.UUID]notes)
	return nil
}

// Query asks for a player's notes.
type Query struct {
	PlayerID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.PlayerID.String()) }

// ReadModel is the player's notes; empty for one who never saved any.
type ReadModel struct {
	Text string
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	return &ReadModel{Text: players[query.PlayerID].text}, nil
}
