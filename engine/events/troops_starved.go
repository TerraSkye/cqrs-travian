package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TroopsStarved)(nil)

func init() {
	cqrs.RegisterEvent(&TroopsStarved{})
}

// TroopsStarved records the troops a village could not feed
// (Automation::starvation): with the granary empty and less crop grown
// than eaten, units die until what they ate is paid. Reinforcements go
// first (by the movement they came by), then the village's own.
type TroopsStarved struct {
	WorldID        uuid.UUID
	VillageID      uuid.UUID
	Own            support.Troops
	Reinforcements map[uuid.UUID]support.Troops // by the party's movement

	// Tick is the world tick this happened at, so a village can settle its
	// production up to it before applying the change (economy.Village).
	Tick int64
}

func (e TroopsStarved) EventType() string {
	return "TroopsStarved"
}

func (e TroopsStarved) AggregateID() string {
	return e.VillageID.String()
}
