package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TrapTriggered)(nil)

func init() {
	cqrs.RegisterEvent(&TrapTriggered{})
}

type TrapTriggered struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	AttackerVillage uuid.UUID
	TrappedTroops   support.Troops
	TrapsUsed       int
	TrapsRemaining  int
}

func (e TrapTriggered) EventType() string {
	return cqrs.TypeName(e)
}

func (e TrapTriggered) AggregateID() string {
	return e.VillageID.String()
}
