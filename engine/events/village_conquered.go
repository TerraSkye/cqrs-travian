package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*VillageConquered)(nil)

func init() {
	cqrs.RegisterEvent(&VillageConquered{})
}

// VillageConquered records a village changing hands after a chief attack
// brought its loyalty to 0: it belongs to NewOwnerID of Tribe from Tick
// on, with loyalty 0, no troops of its own (stationed reinforcements
// stay), no research, no smithy upgrades and no
// training queue; the building losses are their own events.
type VillageConquered struct {
	WorldID          uuid.UUID
	VillageID        uuid.UUID
	PreviousOwnerID  uuid.UUID
	NewOwnerID       uuid.UUID
	LoyaltyReduction int
	BattleID         uuid.UUID
	AttackerVillage  uuid.UUID
	Tribe            support.Tribe
	Tick             int64
}

func (e VillageConquered) EventType() string {
	return "VillageConquered"
}

func (e VillageConquered) AggregateID() string {
	return e.VillageID.String()
}
