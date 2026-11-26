package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TroopsKilled)(nil)

func init() {
	cqrs.RegisterEvent(&TroopsKilled{})
}

type TroopsKilled struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	OwnerID   uuid.UUID
	BattleID  uuid.UUID
	Troops    support.Troops

	// Tick is the world tick this happened at, so a village can settle its
	// production up to it before applying the change (economy.Village).
	Tick int64
}

func (e TroopsKilled) EventType() string {
	return "TroopsKilled"
}

func (e TroopsKilled) AggregateID() string {
	return e.VillageID.String()
}
