package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*HeroDied)(nil)

func init() {
	cqrs.RegisterEvent(&HeroDied{})
}

type HeroDied struct {
	WorldID  uuid.UUID
	HeroID   uuid.UUID
	PlayerID uuid.UUID
	BattleID uuid.UUID
	Cause    string
}

func (e HeroDied) EventType() string {
	return cqrs.TypeName(e)
}

func (e HeroDied) AggregateID() string {
	return e.HeroID.String()
}
