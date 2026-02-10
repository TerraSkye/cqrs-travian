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
}

func (e TroopsKilled) EventType() string {
	return cqrs.TypeName(e)
}

func (e TroopsKilled) AggregateID() string {
	return e.VillageID.String()
}
