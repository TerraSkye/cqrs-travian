package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ReinforcementRecalled)(nil)

func init() {
	cqrs.RegisterEvent(&ReinforcementRecalled{})
}

// ReinforcementRecalled is "Send back" on a stationed reinforcement
// (a2b.php?w= by the host, ?r= by the sender; Units::sendTroopsBack):
// Troops leave the party that came by MovementID and walk home as
// ReturnMovementID, back in FromVillageID at ReturnTick.
type ReinforcementRecalled struct {
	WorldID          uuid.UUID
	MovementID       uuid.UUID // the stationed party's
	ReturnMovementID uuid.UUID // the walk home
	FromVillageID    uuid.UUID // home
	ToVillageID      uuid.UUID // where they were stationed
	Troops           support.Troops
	ReturnTick       int64 // when the troops are home

	// Tick is the world tick this happened at, so a village can settle its
	// production up to it before applying the change (economy.Village).
	Tick int64
}

func (e ReinforcementRecalled) EventType() string {
	return "ReinforcementRecalled"
}

func (e ReinforcementRecalled) AggregateID() string {
	return e.ToVillageID.String()
}
