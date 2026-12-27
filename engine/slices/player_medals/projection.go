// Package player_medals is the read model of the weekly medals
// (MedalsAwarded): a player's for the profile's medal list and its [#id]
// BB codes (Database::getProfileMedal), an alliance's for its overview
// and description form (getProfileMedalAlly).
package player_medals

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

const ProjectionName = "player_medals"

// Medal is a medal with the week it was awarded in.
type Medal struct {
	events.Medal
	WorldID uuid.UUID
	Week    int
}

var (
	mu        sync.RWMutex
	players   = make(map[uuid.UUID][]Medal)
	alliances = make(map[uuid.UUID][]Medal)
)

func NewProjector() *cqrs.EventGroupProcessor {
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(func(_ context.Context, e *events.MedalsAwarded) error {
			mu.Lock()
			defer mu.Unlock()
			for _, m := range e.Medals {
				players[m.PlayerID] = append(players[m.PlayerID], Medal{Medal: m, WorldID: e.WorldID, Week: e.Week})
			}
			for _, m := range e.AllianceMedals {
				alliances[m.AllianceID] = append(alliances[m.AllianceID], Medal{Medal: m, WorldID: e.WorldID, Week: e.Week})
			}
			return nil
		}),
		cqrs.OnEvent(func(_ context.Context, e *events.WorldEnded) error {
			mu.Lock()
			defer mu.Unlock()
			for _, owners := range []map[uuid.UUID][]Medal{players, alliances} {
				for id, list := range owners {
					if len(list) > 0 && list[0].WorldID == e.WorldID {
						delete(owners, id)
					}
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
	players = make(map[uuid.UUID][]Medal)
	alliances = make(map[uuid.UUID][]Medal)
	return nil
}

// Query asks for a player's medals.
type Query struct {
	PlayerID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.PlayerID.String()) }

// ReadModel is the player's medals, the newest first (ORDER BY id DESC).
type ReadModel struct {
	Data []Medal
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	return &ReadModel{Data: newestFirst(players[query.PlayerID])}, nil
}

// AllianceQuery asks for an alliance's medals.
type AllianceQuery struct {
	AllianceID uuid.UUID
}

func (q AllianceQuery) ID() []byte { return []byte(q.AllianceID.String()) }

func HandleAllianceQuery(ctx context.Context, query AllianceQuery) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	return &ReadModel{Data: newestFirst(alliances[query.AllianceID])}, nil
}

func newestFirst(list []Medal) []Medal {
	list = slices.Clone(list)
	slices.Reverse(list)
	return list
}
