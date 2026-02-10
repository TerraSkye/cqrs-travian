package events

import (
	"cqrs-travian/engine/support"
	"cqrs-travian/world"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*PlayerJoinedWorld)(nil)

func init() {
	cqrs.RegisterEvent(&PlayerJoinedWorld{})
}

type PlayerJoinedWorld struct {
	WorldID    uuid.UUID
	PlayerID   uuid.UUID
	AccountID  uuid.UUID
	Username   string
	Tribe      support.Tribe
	Coordinate world.Coordinate
}

func (e PlayerJoinedWorld) EventType() string {
	return cqrs.TypeName(e)
}

func (e PlayerJoinedWorld) AggregateID() string {
	return e.PlayerID.String()
}
