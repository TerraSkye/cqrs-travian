package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceInvitationAccepted)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceInvitationAccepted{})
}

type AllianceInvitationAccepted struct {
	WorldID      uuid.UUID
	AllianceID   uuid.UUID
	InvitationID uuid.UUID
	PlayerID     uuid.UUID
}

func (e AllianceInvitationAccepted) EventType() string {
	return "AllianceInvitationAccepted"
}

func (e AllianceInvitationAccepted) AggregateID() string {
	return e.AllianceID.String()
}
