package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*HeroCreated)(nil)

func init() {
	cqrs.RegisterEvent(&HeroCreated{})
}

type HeroCreated struct {
	WorldID   uuid.UUID
	PlayerID  uuid.UUID
	HeroID    uuid.UUID
	VillageID uuid.UUID
	Tribe     support.Tribe
}

func (e HeroCreated) EventType() string {
	return cqrs.TypeName(e)
}

func (e HeroCreated) AggregateID() string {
	return e.HeroID.String()
}
