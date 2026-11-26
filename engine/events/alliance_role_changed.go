package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceRoleChanged)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceRoleChanged{})
}

type AllianceRoleChanged struct {
	WorldID    uuid.UUID
	AllianceID uuid.UUID
	PlayerID   uuid.UUID
	OldRole    support.AllianceRole
	NewRole    support.AllianceRole
	ChangedBy  uuid.UUID
}

func (e AllianceRoleChanged) EventType() string {
	return "AllianceRoleChanged"
}

func (e AllianceRoleChanged) AggregateID() string {
	return e.AllianceID.String()
}
