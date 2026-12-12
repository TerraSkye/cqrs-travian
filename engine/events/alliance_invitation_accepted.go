package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceInvitationAccepted)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceInvitationAccepted{})
}

// AllianceInvitationAccepted closes an invitation; AllianceMemberJoined
// follows it on the same stream.
type AllianceInvitationAccepted struct {
	WorldID      uuid.UUID
	AllianceID   uuid.UUID
	InvitationID uuid.UUID
	PlayerID     uuid.UUID
	Tick         int64
}

func (e AllianceInvitationAccepted) EventType() string {
	return "AllianceInvitationAccepted"
}

func (e AllianceInvitationAccepted) AggregateID() string {
	return e.AllianceID.String()
}
