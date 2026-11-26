package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceMemberJoined)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceMemberJoined{})
}

type AllianceMemberJoined struct {
	WorldID    uuid.UUID
	AllianceID uuid.UUID
	PlayerID   uuid.UUID
	Role       support.AllianceRole
}

func (e AllianceMemberJoined) EventType() string {
	return "AllianceMemberJoined"
}

func (e AllianceMemberJoined) AggregateID() string {
	return e.AllianceID.String()
}
