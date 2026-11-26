package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceDescriptionUpdated)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceDescriptionUpdated{})
}

type AllianceDescriptionUpdated struct {
	WorldID        uuid.UUID
	AllianceID     uuid.UUID
	OldDescription string
	NewDescription string
}

func (e AllianceDescriptionUpdated) EventType() string {
	return "AllianceDescriptionUpdated"
}

func (e AllianceDescriptionUpdated) AggregateID() string {
	return e.AllianceID.String()
}
