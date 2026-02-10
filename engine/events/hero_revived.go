package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*HeroRevived)(nil)

func init() {
	cqrs.RegisterEvent(&HeroRevived{})
}

type HeroRevived struct {
	WorldID   uuid.UUID
	HeroID    uuid.UUID
	PlayerID  uuid.UUID
	VillageID uuid.UUID
	Health    int
}

func (e HeroRevived) EventType() string {
	return cqrs.TypeName(e)
}

func (e HeroRevived) AggregateID() string {
	return e.HeroID.String()
}
