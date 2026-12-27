package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ReportUnarchived)(nil)

func init() {
	cqrs.RegisterEvent(&ReportUnarchived{})
}

// ReportUnarchived: the player moved the player's copy of the report back out of the archive (the archive's back button; Database::unarchiveNotice).
type ReportUnarchived struct {
	WorldID  uuid.UUID
	ReportID uuid.UUID
	PlayerID uuid.UUID
}

func (e ReportUnarchived) EventType() string {
	return "ReportUnarchived"
}

func (e ReportUnarchived) AggregateID() string {
	return e.ReportID.String()
}
