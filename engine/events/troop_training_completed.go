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

	// Tick is the world tick this happened at, so a village can settle its
	// production up to it before applying the change (economy.Village).
	Tick int64
}

func (e TroopTrainingCompleted) EventType() string {
	return "TroopTrainingCompleted"
}

func (e TroopTrainingCompleted) AggregateID() string {
	return e.VillageID.String()
}
