package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ReportCreated)(nil)

func init() {
	cqrs.RegisterEvent(&ReportCreated{})
}

type ReportCreated struct {
	WorldID       uuid.UUID
	ReportID      uuid.UUID
	PlayerID      uuid.UUID
	ReportType    support.ReportType
	Title         string
	RelatedID     uuid.UUID
	CreatedAtTick int64 // Tick when report was created
}

func (e ReportCreated) EventType() string {
	return cqrs.TypeName(e)
}

func (e ReportCreated) AggregateID() string {
	return e.ReportID.String()
}
