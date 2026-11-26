package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ActiveVillageSwitched)(nil)

func init() {
	cqrs.RegisterEvent(&ActiveVillageSwitched{})
}

// ActiveVillageSwitched records that a session's server-side "acting from"
// village changed. Sessions are always scoped to exactly one village at a
// time; the village is never carried in the URL/request, so this is the
// only place that context lives.
type ActiveVillageSwitched struct {
	WorldID   uuid.UUID
	Username  string
	SessionID uuid.UUID
	VillageID uuid.UUID
}

func (e ActiveVillageSwitched) EventType() string {
	return "ActiveVillageSwitched"
}

func (e ActiveVillageSwitched) AggregateID() string {
	return e.WorldID.String()
}
