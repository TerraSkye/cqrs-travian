package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*OasisAbandoned)(nil)

func init() {
	cqrs.RegisterEvent(&OasisAbandoned{})
}

type OasisAbandoned struct {
	WorldID   uuid.UUID
	OasisID   uuid.UUID
	VillageID uuid.UUID
	PlayerID  uuid.UUID
}

func (e OasisAbandoned) EventType() string {
	return cqrs.TypeName(e)
}

func (e OasisAbandoned) AggregateID() string {
	return e.OasisID.String()
}
