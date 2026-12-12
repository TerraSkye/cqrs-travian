package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceDisbanded)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceDisbanded{})
}

// AllianceDisbanded ends an alliance's stream: its last member left or
// was kicked (Database::deleteAlliance removes an alliance with no
// members). LastMemberID is who that was.
type AllianceDisbanded struct {
	WorldID      uuid.UUID
	AllianceID   uuid.UUID
	LastMemberID uuid.UUID
	Tick         int64
}

func (e AllianceDisbanded) EventType() string {
	return "AllianceDisbanded"
}

func (e AllianceDisbanded) AggregateID() string {
	return e.AllianceID.String()
}
