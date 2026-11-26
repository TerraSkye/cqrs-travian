package events

import (
	support "cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*SpyMissionCompleted)(nil)

func init() {
	cqrs.RegisterEvent(&SpyMissionCompleted{})
}

type SpyMissionCompleted struct {
	WorldID         uuid.UUID
	MissionID       uuid.UUID
	AttackerVillage uuid.UUID
	DefenderVillage uuid.UUID
	Success         bool
	SpiesSent       int
	SpiesLost       int
	DefenderSpies   int
	ResourcesFound  support.Resources
	TroopsFound     support.Troops
	DefensesFound   bool
}

func (e SpyMissionCompleted) EventType() string {
	return "SpyMissionCompleted"
}

func (e SpyMissionCompleted) AggregateID() string {
	return e.MissionID.String()
}
