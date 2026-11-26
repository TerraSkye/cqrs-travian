package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*VillageAbandoned)(nil)

func init() {
	cqrs.RegisterEvent(&VillageAbandoned{})
}

type VillageAbandoned struct {
	WorldID   uuid.UUID
	PlayerID  uuid.UUID
	VillageID uuid.UUID
}

func (e VillageAbandoned) EventType() string {
	return "VillageAbandoned"
}

func (e VillageAbandoned) AggregateID() string {
	return e.VillageID.String()
}
