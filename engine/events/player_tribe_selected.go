package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*PlayerTribeSelected)(nil)

func init() {
	cqrs.RegisterEvent(&PlayerTribeSelected{})
}

type PlayerTribeSelected struct {
	WorldID  uuid.UUID
	PlayerID uuid.UUID
	Tribe    support.Tribe
}

func (e PlayerTribeSelected) EventType() string {
	return "PlayerTribeSelected"
}

func (e PlayerTribeSelected) AggregateID() string {
	return e.PlayerID.String()
}
