package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*WorldWonderLevelIncreased)(nil)

func init() {
	cqrs.RegisterEvent(&WorldWonderLevelIncreased{})
}

type WorldWonderLevelIncreased struct {
	WorldID    uuid.UUID
	VillageID  uuid.UUID
	AllianceID uuid.UUID
	OldLevel   int
	NewLevel   int
}

func (e WorldWonderLevelIncreased) EventType() string {
	return "WorldWonderLevelIncreased"
}

func (e WorldWonderLevelIncreased) AggregateID() string {
	return e.VillageID.String()
}
