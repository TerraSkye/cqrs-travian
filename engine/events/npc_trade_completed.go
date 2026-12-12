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

// NPCTradeCompleted records that the village's stock was redistributed
// among the four resources by the NPC merchant. The balance change itself
// comes as ResourcesConsumed (OldResources) and ResourcesReceived
// (NewResources) on the same stream, so every village state and read
// model sees it without knowing this event.
type NPCTradeCompleted struct {
	WorldID      uuid.UUID
	VillageID    uuid.UUID
	PlayerID     uuid.UUID
	OldResources support.Resources
	NewResources support.Resources
	GoldSpent    int

	// Tick is the world tick this happened at, so a village can settle
	// its production up to it before applying the change.
	Tick int64
}

func (e NPCTradeCompleted) EventType() string {
	return "NPCTradeCompleted"
}

func (e NPCTradeCompleted) AggregateID() string {
	return e.VillageID.String()
}
