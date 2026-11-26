package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*NPCTradeCompleted)(nil)

func init() {
	cqrs.RegisterEvent(&NPCTradeCompleted{})
}

type NPCTradeCompleted struct {
	WorldID      uuid.UUID
	VillageID    uuid.UUID
	OldResources support.Resources
	NewResources support.Resources
	GoldSpent    int
}

func (e NPCTradeCompleted) EventType() string {
	return "NPCTradeCompleted"
}

func (e NPCTradeCompleted) AggregateID() string {
	return e.VillageID.String()
}
