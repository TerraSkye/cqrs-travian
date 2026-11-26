package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*HeroAttributeAssigned)(nil)

func init() {
	cqrs.RegisterEvent(&HeroAttributeAssigned{})
}

type HeroAttributeAssigned struct {
	WorldID   uuid.UUID
	HeroID    uuid.UUID
	Attribute support.HeroAttribute
	Points    int
}

func (e HeroAttributeAssigned) EventType() string {
	return "HeroAttributeAssigned"
}

func (e HeroAttributeAssigned) AggregateID() string {
	return e.HeroID.String()
}
