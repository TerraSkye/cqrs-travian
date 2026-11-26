package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*PlayerSittingEnabled)(nil)

func init() {
	cqrs.RegisterEvent(&PlayerSittingEnabled{})
}

type PlayerSittingEnabled struct {
	WorldID  uuid.UUID
	PlayerID uuid.UUID
	SitterID uuid.UUID
}

func (e PlayerSittingEnabled) EventType() string {
	return "PlayerSittingEnabled"
}

func (e PlayerSittingEnabled) AggregateID() string {
	return e.PlayerID.String()
}
