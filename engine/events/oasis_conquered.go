package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*OasisConquered)(nil)

func init() {
	cqrs.RegisterEvent(&OasisConquered{})
}

type OasisConquered struct {
	WorldID   uuid.UUID
	OasisID   uuid.UUID
	VillageID uuid.UUID
	PlayerID  uuid.UUID
	OasisType support.OasisType
	X         int
	Y         int
}

func (e OasisConquered) EventType() string {
	return cqrs.TypeName(e)
}

func (e OasisConquered) AggregateID() string {
	return e.OasisID.String()
}
