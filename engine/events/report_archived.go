package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ReportArchived)(nil)

func init() {
	cqrs.RegisterEvent(&ReportArchived{})
}

// ReportArchived: the player moved the player's copy of the report into the Plus archive (berichte.php?t=5; Database::archiveNotice).
type ReportArchived struct {
	WorldID  uuid.UUID
	ReportID uuid.UUID
	PlayerID uuid.UUID
}

func (e ReportArchived) EventType() string {
	return "ReportArchived"
}

func (e ReportArchived) AggregateID() string {
	return e.ReportID.String()
}
