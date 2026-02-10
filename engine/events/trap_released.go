package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TrapReleased)(nil)

func init() {
	cqrs.RegisterEvent(&TrapReleased{})
}

type TrapReleased struct {
	WorldID        uuid.UUID
	VillageID      uuid.UUID
	OwnerVillage   uuid.UUID
	ReleasedTroops support.Troops
	ReleaseType    string
}

func (e TrapReleased) EventType() string {
	return cqrs.TypeName(e)
}

func (e TrapReleased) AggregateID() string {
	return e.VillageID.String()
}
