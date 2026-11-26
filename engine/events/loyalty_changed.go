package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*LoyaltyChanged)(nil)

func init() {
	cqrs.RegisterEvent(&LoyaltyChanged{})
}

type LoyaltyChanged struct {
	WorldID    uuid.UUID
	VillageID  uuid.UUID
	OldLoyalty int
	NewLoyalty int
	AttackerID uuid.UUID
}

func (e LoyaltyChanged) EventType() string {
	return "LoyaltyChanged"
}

func (e LoyaltyChanged) AggregateID() string {
	return e.VillageID.String()
}
