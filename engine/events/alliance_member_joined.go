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

// AllianceMemberJoined adds a member: the founder on creation (every
// permission, title "Alliance founder") or an invited player on
// acceptance (no permissions, no title; Database::createAlliPermissions).
type AllianceMemberJoined struct {
	WorldID     uuid.UUID
	AllianceID  uuid.UUID
	PlayerID    uuid.UUID
	Role        support.AllianceRole
	Permissions support.AlliancePermissions
	Title       string
	Tick        int64
}

func (e AllianceMemberJoined) EventType() string {
	return "AllianceMemberJoined"
}

func (e AllianceMemberJoined) AggregateID() string {
	return e.AllianceID.String()
}
