// Package player_profiles is the read model of the players' profiles as
// they saved them (PlayerProfileChanged): what spieler.php shows under the
// player's figures and what the "Change profile" form starts from.
package player_profiles

import (
	"context"
	"sync"
	"time"

	"cqrs-travian/engine/events"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "player_profiles"

// Profile is a player's profile; the zero value is one never saved.
type Profile struct {
	WorldID                         uuid.UUID
	BirthYear, BirthMonth, BirthDay int
	Gender                          int
	Location                        string
	Description                     string // beside the details (desc2)
	Note                            string // under them (desc1)
}

// Age is the player's age on day now, as overview.tpl worked it out from
// the birthday; ok is false without one.
func (p Profile) Age(now time.Time) (age int, ok bool) {
	if p.BirthYear == 0 {
		return 0, false
	}
	age = now.Year() - p.BirthYear
	if int(now.Month()) < p.BirthMonth || (int(now.Month()) == p.BirthMonth && now.Day() < p.BirthDay) {
		age--
	}
	return age, true
}

var (
	mu       sync.RWMutex
	profiles = make(map[uuid.UUID]Profile)
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onPlayerProfileChanged),
		cqrs.OnEvent(p.onWorldEnded),
	)
}

func NewProjection() projection.Definition {
	processor := NewProjector()
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: Reset}
}

func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	profiles = make(map[uuid.UUID]Profile)
	return nil
}

func (p *projector) onPlayerProfileChanged(_ context.Context, e *events.PlayerProfileChanged) error {
	mu.Lock()
	defer mu.Unlock()
	profiles[e.PlayerID] = Profile{WorldID: e.WorldID, BirthYear: e.BirthYear, BirthMonth: e.BirthMonth, BirthDay: e.BirthDay, Gender: e.Gender, Location: e.Location, Description: e.Description, Note: e.Note}
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, e *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	for id, profile := range profiles {
		if profile.WorldID == e.WorldID {
			delete(profiles, id)
		}
	}
	return nil
}

// Query asks for a player's profile.
type Query struct {
	PlayerID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.PlayerID.String()) }

// ReadModel is the player's profile; a player who never saved one has the
// empty profile, not an error.
type ReadModel struct {
	Data Profile
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	return &ReadModel{Data: profiles[query.PlayerID]}, nil
}
