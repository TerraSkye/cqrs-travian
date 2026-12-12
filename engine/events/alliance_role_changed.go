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

// AllianceRoleChanged records a member's new position (title) and
// permission bits (Alliance::changeUserPermissions, changepos.tpl).
type AllianceRoleChanged struct {
	WorldID        uuid.UUID
	AllianceID     uuid.UUID
	PlayerID       uuid.UUID
	OldRole        support.AllianceRole
	NewRole        support.AllianceRole
	ChangedBy      uuid.UUID
	OldPermissions support.AlliancePermissions
	NewPermissions support.AlliancePermissions
	OldTitle       string
	NewTitle       string
	Tick           int64
}

func (e AllianceRoleChanged) EventType() string {
	return "AllianceRoleChanged"
}

func (e AllianceRoleChanged) AggregateID() string {
	return e.AllianceID.String()
}
