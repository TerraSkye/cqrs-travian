package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceDescriptionUpdated)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceDescriptionUpdated{})
}

// AllianceDescriptionUpdated records the profile edit of allidesc.tpl: the
// public description (be1, legacy alidata.desc) and the internal notice
// (be2, legacy alidata.notice).
type AllianceDescriptionUpdated struct {
	WorldID        uuid.UUID
	AllianceID     uuid.UUID
	OldDescription string
	NewDescription string
	OldNotice      string
	NewNotice      string
	ChangedBy      uuid.UUID
	Tick           int64
}

func (e AllianceDescriptionUpdated) EventType() string {
	return "AllianceDescriptionUpdated"
}

func (e AllianceDescriptionUpdated) AggregateID() string {
	return e.AllianceID.String()
}
