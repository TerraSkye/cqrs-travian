package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceDisbanded)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceDisbanded{})
}

type AllianceDisbanded struct {
	WorldID    uuid.UUID
	AllianceID uuid.UUID
}

func (e AllianceDisbanded) EventType() string {
	return "AllianceDisbanded"
}

func (e AllianceDisbanded) AggregateID() string {
	return e.AllianceID.String()
}
