package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ResourcesProduced)(nil)

func init() {
	cqrs.RegisterEvent(&ResourcesProduced{})
}

// ResourcesProduced records what a village produced up to TickCount.
// Production is an hourly rate paid out in whole units; Carry is what was
// earned but not yet paid, in resource-seconds (0 to 3599 per resource),
// so no production is lost between payouts.
type ResourcesProduced struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	Amount    support.Resources
	Carry     support.Resources
	TickCount int64
}

func (e ResourcesProduced) EventType() string {
	return "ResourcesProduced"
}

func (e ResourcesProduced) AggregateID() string {
	return e.VillageID.String()
}
