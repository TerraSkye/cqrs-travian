package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*PlusAccountActivated)(nil)

func init() {
	cqrs.RegisterEvent(&PlusAccountActivated{})
}

type PlusAccountActivated struct {
	WorldID       uuid.UUID
	PlayerID      uuid.UUID
	ActivatedTick int64 // Tick when Plus was activated
	ExpiresTick   int64 // Tick when Plus expires
	GoldSpent     int
}

func (e PlusAccountActivated) EventType() string {
	return "PlusAccountActivated"
}

func (e PlusAccountActivated) AggregateID() string {
	return e.PlayerID.String()
}
