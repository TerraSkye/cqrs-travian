package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ReportRead)(nil)

func init() {
	cqrs.RegisterEvent(&ReportRead{})
}

type ReportRead struct {
	WorldID    uuid.UUID
	ReportID   uuid.UUID
	PlayerID   uuid.UUID
	ReadAtTick int64 // Tick when report was read
}

func (e ReportRead) EventType() string {
	return cqrs.TypeName(e)
}

func (e ReportRead) AggregateID() string {
	return e.ReportID.String()
}
