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
}

func (e WallDamaged) EventType() string {
	return cqrs.TypeName(e)
}

func (e WallDamaged) AggregateID() string {
	return e.VillageID.String()
}
