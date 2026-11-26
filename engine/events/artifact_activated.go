package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ArtifactActivated)(nil)

func init() {
	cqrs.RegisterEvent(&ArtifactActivated{})
}

type ArtifactActivated struct {
	WorldID       uuid.UUID
	ArtifactID    uuid.UUID
	VillageID     uuid.UUID
	PlayerID      uuid.UUID
	ActivatedTick int64 // Tick when artifact was activated
}

func (e ArtifactActivated) EventType() string {
	return "ArtifactActivated"
}

func (e ArtifactActivated) AggregateID() string {
	return e.ArtifactID.String()
}
