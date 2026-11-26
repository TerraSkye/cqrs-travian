package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*OasisAnimalsSpawned)(nil)

func init() {
	cqrs.RegisterEvent(&OasisAnimalsSpawned{})
}

type OasisAnimalsSpawned struct {
	WorldID uuid.UUID
	OasisID uuid.UUID
	Animals support.Troops
}

func (e OasisAnimalsSpawned) EventType() string {
	return "OasisAnimalsSpawned"
}

func (e OasisAnimalsSpawned) AggregateID() string {
	return e.OasisID.String()
}
