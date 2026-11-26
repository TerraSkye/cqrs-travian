package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TroopTrainingCompleted)(nil)

func init() {
	cqrs.RegisterEvent(&TroopTrainingCompleted{})
}

type TroopTrainingCompleted struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	QueueID   uuid.UUID
	TroopType support.TroopType
	Amount    int
}

func (e TroopTrainingCompleted) EventType() string {
	return "TroopTrainingCompleted"
}

func (e TroopTrainingCompleted) AggregateID() string {
	return e.VillageID.String()
}
