package events

import (
	support2 "cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*OasisRaided)(nil)

func init() {
	cqrs.RegisterEvent(&OasisRaided{})
}

type OasisRaided struct {
	WorldID         uuid.UUID
	OasisID         uuid.UUID
	AttackerVillage uuid.UUID
	AnimalsKilled   support2.Troops
	ResourcesLooted support2.Resources
}

func (e OasisRaided) EventType() string {
	return cqrs.TypeName(e)
}

func (e OasisRaided) AggregateID() string {
	return e.OasisID.String()
}
