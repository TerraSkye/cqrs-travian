package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*VillageConquered)(nil)

func init() {
	cqrs.RegisterEvent(&VillageConquered{})
}

type VillageConquered struct {
	WorldID          uuid.UUID
	VillageID        uuid.UUID
	PreviousOwnerID  uuid.UUID
	NewOwnerID       uuid.UUID
	LoyaltyReduction int
}

func (e VillageConquered) EventType() string {
	return "VillageConquered"
}

func (e VillageConquered) AggregateID() string {
	return e.VillageID.String()
}
