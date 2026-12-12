package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceRenamed)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceRenamed{})
}

// AllianceRenamed records a new tag and name (Alliance::changeAliName,
// Templates/Alliance/changename.tpl).
type AllianceRenamed struct {
	WorldID    uuid.UUID
	AllianceID uuid.UUID
	OldName    string
	NewName    string
	OldTag     string
	NewTag     string
	ChangedBy  uuid.UUID
	Tick       int64
}

func (e AllianceRenamed) EventType() string {
	return "AllianceRenamed"
}

func (e AllianceRenamed) AggregateID() string {
	return e.AllianceID.String()
}
