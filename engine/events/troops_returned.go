package events

import (
	support "cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TroopsReturned)(nil)

func init() {
	cqrs.RegisterEvent(&TroopsReturned{})
}

type TroopsReturned struct {
	WorldID    uuid.UUID
	MovementID uuid.UUID
	VillageID  uuid.UUID
	Troops     support.Troops
	Resources  support.Resources
}

func (e TroopsReturned) EventType() string {
	return "TroopsReturned"
}

func (e TroopsReturned) AggregateID() string {
	return e.VillageID.String()
}
