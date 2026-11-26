package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ReinforcementRecalled)(nil)

func init() {
	cqrs.RegisterEvent(&ReinforcementRecalled{})
}

type ReinforcementRecalled struct {
	WorldID       uuid.UUID
	MovementID    uuid.UUID
	FromVillageID uuid.UUID
	ToVillageID   uuid.UUID
	Troops        support.Troops
	ReturnTick    int64 // Tick when troops will return home
}

func (e ReinforcementRecalled) EventType() string {
	return "ReinforcementRecalled"
}

func (e ReinforcementRecalled) AggregateID() string {
	return e.ToVillageID.String()
}
