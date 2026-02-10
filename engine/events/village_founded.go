package events

import (
	"cqrs-travian/world"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*VillageFounded)(nil)

func init() {
	cqrs.RegisterEvent(&VillageFounded{})
}

type VillageFounded struct {
	WorldID       uuid.UUID
	PlayerID      uuid.UUID
	VillageID     uuid.UUID
	SourceVillage uuid.UUID
	Name          string
	Coordinate    world.Coordinate
	SettlersUsed  int
}

func (e VillageFounded) EventType() string {
	return cqrs.TypeName(e)
}

func (e VillageFounded) AggregateID() string {
	return e.VillageID.String()
}
