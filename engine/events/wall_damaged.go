package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*WallDamaged)(nil)

func init() {
	cqrs.RegisterEvent(&WallDamaged{})
}

type WallDamaged struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	BattleID  uuid.UUID
	OldLevel  int
	NewLevel  int
	RamsUsed  int

	// Tick is the world tick this happened at, so a village can settle its
	// production up to it before applying the change (economy.Village).
	Tick int64
}

func (e WallDamaged) EventType() string {
	return "WallDamaged"
}

func (e WallDamaged) AggregateID() string {
	return e.VillageID.String()
}
