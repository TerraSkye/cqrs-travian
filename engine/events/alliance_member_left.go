package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceMemberLeft)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceMemberLeft{})
}

// AllianceMemberLeft removes a member who quit (Alliance::quitally). When
// the founder left an alliance with other members, NewLeaderID is the
// replacement they named, who takes over with every permission and the
// title "Alliance Leader" (Alliance.php:547-551).
type AllianceMemberLeft struct {
	WorldID     uuid.UUID
	AllianceID  uuid.UUID
	PlayerID    uuid.UUID
	NewLeaderID uuid.UUID
	Tick        int64
}

func (e AllianceMemberLeft) EventType() string {
	return "AllianceMemberLeft"
}

func (e AllianceMemberLeft) AggregateID() string {
	return e.AllianceID.String()
}
