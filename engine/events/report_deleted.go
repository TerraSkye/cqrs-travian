package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ReportDeleted)(nil)

func init() {
	cqrs.RegisterEvent(&ReportDeleted{})
}

type ReportDeleted struct {
	WorldID  uuid.UUID
	ReportID uuid.UUID
	PlayerID uuid.UUID
}

func (e ReportDeleted) EventType() string {
	return cqrs.TypeName(e)
}

func (e ReportDeleted) AggregateID() string {
	return e.ReportID.String()
}
