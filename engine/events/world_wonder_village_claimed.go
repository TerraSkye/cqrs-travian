package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*WorldWonderVillageClaimed)(nil)

func init() {
	cqrs.RegisterEvent(&WorldWonderVillageClaimed{})
}

type WorldWonderVillageClaimed struct {
	WorldID    uuid.UUID
	VillageID  uuid.UUID
	PlayerID   uuid.UUID
	AllianceID uuid.UUID
	X          int
	Y          int
}

func (e WorldWonderVillageClaimed) EventType() string {
	return "WorldWonderVillageClaimed"
}

func (e WorldWonderVillageClaimed) AggregateID() string {
	return e.VillageID.String()
}
