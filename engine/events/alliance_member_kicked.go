package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceMemberKicked)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceMemberKicked{})
}

type AllianceMemberKicked struct {
	WorldID    uuid.UUID
	AllianceID uuid.UUID
	PlayerID   uuid.UUID
	KickedByID uuid.UUID
	Reason     string
}

func (e AllianceMemberKicked) EventType() string {
	return "AllianceMemberKicked"
}

func (e AllianceMemberKicked) AggregateID() string {
	return e.AllianceID.String()
}
