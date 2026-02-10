package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*HeroLeveledUp)(nil)

func init() {
	cqrs.RegisterEvent(&HeroLeveledUp{})
}

type HeroLeveledUp struct {
	WorldID     uuid.UUID
	HeroID      uuid.UUID
	PlayerID    uuid.UUID
	OldLevel    int
	NewLevel    int
	SkillPoints int
}

func (e HeroLeveledUp) EventType() string {
	return cqrs.TypeName(e)
}

func (e HeroLeveledUp) AggregateID() string {
	return e.HeroID.String()
}
