package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*HeroHealthChanged)(nil)

func init() {
	cqrs.RegisterEvent(&HeroHealthChanged{})
}

type HeroHealthChanged struct {
	WorldID   uuid.UUID
	HeroID    uuid.UUID
	OldHealth int
	NewHealth int
	Reason    string
}

func (e HeroHealthChanged) EventType() string {
	return "HeroHealthChanged"
}

func (e HeroHealthChanged) AggregateID() string {
	return e.HeroID.String()
}
