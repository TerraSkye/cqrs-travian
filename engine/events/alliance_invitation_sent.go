package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceInvitationSent)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceInvitationSent{})
}

type AllianceInvitationSent struct {
	WorldID      uuid.UUID
	AllianceID   uuid.UUID
	InvitationID uuid.UUID
	InviterID    uuid.UUID
	InviteeID    uuid.UUID
	SentTick     int64 // Tick when invitation was sent
	ExpiresTick  int64 // Tick when invitation expires
}

func (e AllianceInvitationSent) EventType() string {
	return "AllianceInvitationSent"
}

func (e AllianceInvitationSent) AggregateID() string {
	return e.AllianceID.String()
}
