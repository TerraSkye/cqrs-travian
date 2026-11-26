package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceCreated)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceCreated{})
}

type AllianceCreated struct {
	WorldID     uuid.UUID
	AllianceID  uuid.UUID
	FounderID   uuid.UUID
	Name        string
	Tag         string
	Description string
}

func (e AllianceCreated) EventType() string {
	return "AllianceCreated"
}

func (e AllianceCreated) AggregateID() string {
	return e.AllianceID.String()
}
