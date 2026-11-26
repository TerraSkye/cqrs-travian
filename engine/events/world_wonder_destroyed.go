package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*WorldWonderDestroyed)(nil)

func init() {
	cqrs.RegisterEvent(&WorldWonderDestroyed{})
}

type WorldWonderDestroyed struct {
	WorldID        uuid.UUID
	VillageID      uuid.UUID
	AllianceID     uuid.UUID
	AttackerPlayer uuid.UUID
	OldLevel       int
	NewLevel       int
}

func (e WorldWonderDestroyed) EventType() string {
	return "WorldWonderDestroyed"
}

func (e WorldWonderDestroyed) AggregateID() string {
	return e.VillageID.String()
}
