package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ResourcesRaided)(nil)

func init() {
	cqrs.RegisterEvent(&ResourcesRaided{})
}

type ResourcesRaided struct {
	WorldID         uuid.UUID
	AttackerVillage uuid.UUID
	DefenderVillage uuid.UUID
	Amount          support.Resources
	CarryCapacity   int64
}

func (e ResourcesRaided) EventType() string {
	return "ResourcesRaided"
}

func (e ResourcesRaided) AggregateID() string {
	return e.DefenderVillage.String()
}
