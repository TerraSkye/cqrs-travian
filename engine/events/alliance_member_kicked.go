package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceMemberKicked)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceMemberKicked{})
}

// AllianceMemberKicked removes a member (Alliance::kickAlliUser). When the
// leader was kicked, NewLeaderID is the member with the most population
// who takes over with every permission (Alliance.php:468-474).
type AllianceMemberKicked struct {
	WorldID     uuid.UUID
	AllianceID  uuid.UUID
	PlayerID    uuid.UUID
	KickedByID  uuid.UUID
	Reason      string
	NewLeaderID uuid.UUID
	Tick        int64
}

func (e AllianceMemberKicked) EventType() string {
	return "AllianceMemberKicked"
}

func (e AllianceMemberKicked) AggregateID() string {
	return e.AllianceID.String()
}
