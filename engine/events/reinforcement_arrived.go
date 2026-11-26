package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ReinforcementArrived)(nil)

func init() {
	cqrs.RegisterEvent(&ReinforcementArrived{})
}

type ReinforcementArrived struct {
	WorldID       uuid.UUID
	MovementID    uuid.UUID
	FromVillageID uuid.UUID
	FromPlayerID  uuid.UUID
	ToVillageID   uuid.UUID
	Troops        support.Troops

	// Tick is the world tick this happened at, so a village can settle its
	// production up to it before applying the change (economy.Village).
	Tick int64
}

func (e ReinforcementArrived) EventType() string {
	return "ReinforcementArrived"
}

func (e ReinforcementArrived) AggregateID() string {
	return e.ToVillageID.String()
}
