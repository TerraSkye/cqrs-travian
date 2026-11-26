package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*CapitalChanged)(nil)

func init() {
	cqrs.RegisterEvent(&CapitalChanged{})
}

type CapitalChanged struct {
	WorldID      uuid.UUID
	PlayerID     uuid.UUID
	OldCapitalID uuid.UUID
	NewCapitalID uuid.UUID
}

func (e CapitalChanged) EventType() string {
	return "CapitalChanged"
}

func (e CapitalChanged) AggregateID() string {
	return e.PlayerID.String()
}
