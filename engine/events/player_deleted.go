package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*PlayerDeleted)(nil)

func init() {
	cqrs.RegisterEvent(&PlayerDeleted{})
}

type PlayerDeleted struct {
	WorldID  uuid.UUID
	PlayerID uuid.UUID
	Reason   string
}

func (e PlayerDeleted) EventType() string {
	return cqrs.TypeName(e)
}

func (e PlayerDeleted) AggregateID() string {
	return e.PlayerID.String()
}
