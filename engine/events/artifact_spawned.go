package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ArtifactSpawned)(nil)

func init() {
	cqrs.RegisterEvent(&ArtifactSpawned{})
}

type ArtifactSpawned struct {
	WorldID      uuid.UUID
	ArtifactID   uuid.UUID
	VillageID    uuid.UUID
	ArtifactType string
	Size         string
	X            int
	Y            int
}

func (e ArtifactSpawned) EventType() string {
	return "ArtifactSpawned"
}

func (e ArtifactSpawned) AggregateID() string {
	return e.ArtifactID.String()
}
