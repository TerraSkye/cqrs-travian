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
	return "VillageFounded"
}

// AggregateID is the world: the founding is a fact of the world, which
// join_world and session read, while the village itself starts its own
// stream with VillageCreated.
func (e VillageFounded) AggregateID() string {
	return e.WorldID.String()
}
