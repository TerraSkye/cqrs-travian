package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceInvitationDeclined)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceInvitationDeclined{})
}

// AllianceInvitationDeclined closes an invitation without a member: the
// invited player refused it (Alliance::rejectInvite), or, with Withdrawn
// set, a member with the invite permission deleted it (Alliance::delInvite;
// DeclinedByID is that member).
type AllianceInvitationDeclined struct {
	WorldID      uuid.UUID
	AllianceID   uuid.UUID
	InvitationID uuid.UUID
	PlayerID     uuid.UUID
	Withdrawn    bool
	DeclinedByID uuid.UUID
	Tick         int64
}

func (e AllianceInvitationDeclined) EventType() string {
	return "AllianceInvitationDeclined"
}

func (e AllianceInvitationDeclined) AggregateID() string {
	return e.AllianceID.String()
}
