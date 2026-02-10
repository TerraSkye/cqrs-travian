package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TroopsArrived)(nil)

func init() {
	cqrs.RegisterEvent(&TroopsArrived{})
}

type TroopsArrived struct {
	WorldID       uuid.UUID
	MovementID    uuid.UUID
	FromVillageID uuid.UUID
	ToVillageID   uuid.UUID
	Troops        support.Troops
	MovementType  support.MovementType
}

func (e TroopsArrived) EventType() string {
	return cqrs.TypeName(e)
}

func (e TroopsArrived) AggregateID() string {
	return e.ToVillageID.String()
}
