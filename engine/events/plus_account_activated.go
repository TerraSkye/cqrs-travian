package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*PlusAccountActivated)(nil)

func init() {
	cqrs.RegisterEvent(&PlusAccountActivated{})
}

// PlusAccountActivated records one activation (or extension) of a Plus
// menu feature: the Plus account or one of the +25% production bonuses.
type PlusAccountActivated struct {
	WorldID       uuid.UUID
	PlayerID      uuid.UUID
	Feature       support.PlusFeature // which feature; empty means the Plus account (older events)
	ActivatedTick int64               // Tick when it was activated
	ExpiresTick   int64               // Tick when it expires
	GoldSpent     int
}

func (e PlusAccountActivated) EventType() string {
	return "PlusAccountActivated"
}

func (e PlusAccountActivated) AggregateID() string {
	return e.PlayerID.String()
}
