package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*LoyaltyChanged)(nil)

func init() {
	cqrs.RegisterEvent(&LoyaltyChanged{})
}

// LoyaltyChanged records a chief attack lowering a village's loyalty:
// from OldLoyalty (regenerated up to Tick) by Reduction to NewLoyalty,
// both floored as the original showed them. Rolls are the side-loaded
// rolls of the surviving chiefs.
type LoyaltyChanged struct {
	WorldID    uuid.UUID
	VillageID  uuid.UUID
	OldLoyalty int
	NewLoyalty int
	AttackerID uuid.UUID
	BattleID   uuid.UUID
	Reduction  int
	Rolls      []int
	Tick       int64
}

func (e LoyaltyChanged) EventType() string {
	return "LoyaltyChanged"
}

func (e LoyaltyChanged) AggregateID() string {
	return e.VillageID.String()
}
