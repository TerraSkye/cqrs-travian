package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*PlayerSittingDisabled)(nil)

func init() {
	cqrs.RegisterEvent(&PlayerSittingDisabled{})
}

type PlayerSittingDisabled struct {
	WorldID  uuid.UUID
	PlayerID uuid.UUID
	SitterID uuid.UUID
}

func (e PlayerSittingDisabled) EventType() string {
	return "PlayerSittingDisabled"
}

func (e PlayerSittingDisabled) AggregateID() string {
	return e.PlayerID.String()
}
