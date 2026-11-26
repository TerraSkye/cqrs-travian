package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*PlayerLoggedIn)(nil)

func init() {
	cqrs.RegisterEvent(&PlayerLoggedIn{})
}

type PlayerLoggedIn struct {
	WorldID   uuid.UUID
	Username  string
	SessionID uuid.UUID
}

func (e PlayerLoggedIn) EventType() string {
	return "PlayerLoggedIn"
}

func (e PlayerLoggedIn) AggregateID() string {
	return e.WorldID.String()
}
