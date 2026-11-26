package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ArtifactCaptured)(nil)

func init() {
	cqrs.RegisterEvent(&ArtifactCaptured{})
}

type ArtifactCaptured struct {
	WorldID         uuid.UUID
	ArtifactID      uuid.UUID
	PreviousVillage uuid.UUID
	PreviousPlayer  uuid.UUID
	NewVillage      uuid.UUID
	NewPlayer       uuid.UUID
}

func (e ArtifactCaptured) EventType() string {
	return "ArtifactCaptured"
}

func (e ArtifactCaptured) AggregateID() string {
	return e.ArtifactID.String()
}
