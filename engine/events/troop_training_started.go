package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TroopTrainingStarted)(nil)

func init() {
	cqrs.RegisterEvent(&TroopTrainingStarted{})
}

type TroopTrainingStarted struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	QueueID   uuid.UUID
	TroopType support.TroopType
	Amount    int
	StartTick int64 // Tick when training started
	EndTick   int64 // Tick when training completes
}

func (e TroopTrainingStarted) EventType() string {
	return "TroopTrainingStarted"
}

func (e TroopTrainingStarted) AggregateID() string {
	return e.VillageID.String()
}
