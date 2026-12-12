package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceCreated)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceCreated{})
}

// AllianceCreated starts an alliance's stream (Alliance::createAlliance).
// The founder is its first member with every permission; MaxMembers is
// what the founder's Embassy allowed at the time (legacy alidata.max),
// kept for the record — the alliances read model recomputes the cap from
// the leader's Embassy as Automation::updateMax did.
type AllianceCreated struct {
	WorldID     uuid.UUID
	AllianceID  uuid.UUID
	FounderID   uuid.UUID
	Name        string
	Tag         string
	Description string
	MaxMembers  int
	Tick        int64
}

func (e AllianceCreated) EventType() string {
	return "AllianceCreated"
}

func (e AllianceCreated) AggregateID() string {
	return e.AllianceID.String()
}
