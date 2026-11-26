package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceInvitationDeclined)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceInvitationDeclined{})
}

type AllianceInvitationDeclined struct {
	WorldID      uuid.UUID
	AllianceID   uuid.UUID
	InvitationID uuid.UUID
	PlayerID     uuid.UUID
}

func (e AllianceInvitationDeclined) EventType() string {
	return "AllianceInvitationDeclined"
}

func (e AllianceInvitationDeclined) AggregateID() string {
	return e.AllianceID.String()
}
