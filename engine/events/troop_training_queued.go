package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TroopTrainingQueued)(nil)

func init() {
	cqrs.RegisterEvent(&TroopTrainingQueued{})
}

type TroopTrainingQueued struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID
	QueueID       uuid.UUID
	TroopType     support.TroopType
	Amount        int
	Cost          support.Resources
	DurationTicks int64 // Duration in game ticks per unit
	BuildingSlot  int
}

func (e TroopTrainingQueued) EventType() string {
	return "TroopTrainingQueued"
}

func (e TroopTrainingQueued) AggregateID() string {
	return e.VillageID.String()
}
