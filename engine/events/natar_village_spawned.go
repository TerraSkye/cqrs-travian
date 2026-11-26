package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*NatarVillageSpawned)(nil)

func init() {
	cqrs.RegisterEvent(&NatarVillageSpawned{})
}

type NatarVillageSpawned struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	Name      string
	X         int
	Y         int
	Size      string
}

func (e NatarVillageSpawned) EventType() string {
	return "NatarVillageSpawned"
}

func (e NatarVillageSpawned) AggregateID() string {
	return e.VillageID.String()
}
