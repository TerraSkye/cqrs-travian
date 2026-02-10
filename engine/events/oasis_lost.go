package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*OasisLost)(nil)

func init() {
	cqrs.RegisterEvent(&OasisLost{})
}

type OasisLost struct {
	WorldID         uuid.UUID
	OasisID         uuid.UUID
	PreviousVillage uuid.UUID
	PreviousPlayer  uuid.UUID
	NewVillage      uuid.UUID
	NewPlayer       uuid.UUID
}

func (e OasisLost) EventType() string {
	return cqrs.TypeName(e)
}

func (e OasisLost) AggregateID() string {
	return e.OasisID.String()
}
