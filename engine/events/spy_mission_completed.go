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

// SpyMissionCompleted records a scouting party reaching DefenderVillage:
// what it lost (only when Detected, that is when the defender had scouts)
// and what it saw, by Option: the resources, or the defences (wall,
// Residence or Palace, crannies); the defender's troops either way.
// Success is whether any scout survived to report. The survivors start
// home at ResolvedTick.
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

	MovementID     uuid.UUID
	AttackerPlayer uuid.UUID
	DefenderPlayer uuid.UUID
	Option         support.ScoutOption
	Detected       bool
	ScoutsSent     support.Troops
	ScoutsLost     support.Troops
	WallLevel      int
	ResidenceLevel int
	PalaceLevel    int
	CrannyCapacity int64
	ResolvedTick   int64
}

func (e SpyMissionCompleted) EventType() string {
	return "SpyMissionCompleted"
}

func (e SpyMissionCompleted) AggregateID() string {
	return e.MissionID.String()
}
