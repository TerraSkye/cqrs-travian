package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceMemberLeft)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceMemberLeft{})
}

type AllianceMemberLeft struct {
	WorldID    uuid.UUID
	AllianceID uuid.UUID
	PlayerID   uuid.UUID
}

func (e AllianceMemberLeft) EventType() string {
	return "AllianceMemberLeft"
}

func (e AllianceMemberLeft) AggregateID() string {
	return e.AllianceID.String()
}
