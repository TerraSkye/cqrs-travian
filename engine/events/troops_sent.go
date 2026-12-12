package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TroopsSent)(nil)

func init() {
	cqrs.RegisterEvent(&TroopsSent{})
}

type TroopsSent struct {
	WorldID       uuid.UUID
	MovementID    uuid.UUID
	FromVillageID uuid.UUID
	ToVillageID   uuid.UUID
	ToX           int
	ToY           int
	TargetIsOasis bool // ToVillageID is an unoccupied oasis's id
	Troops        support.Troops
	MovementType  support.MovementType
	DepartureTick int64 // Tick when troops departed
	ArrivalTick   int64 // Tick when troops arrive
	Resources     support.Resources
	// CatapultTarget is the building the catapults aim at, 0 for a random
	// one; with TwoCatapultRows half of them aim at CatapultTarget2 (0:
	// random) instead (legacy ctar1/ctar2).
	CatapultTarget  support.BuildingType
	CatapultTarget2 support.BuildingType
	TwoCatapultRows bool
	// ScoutOption is what a scouting party looks for.
	ScoutOption support.ScoutOption
}

func (e TroopsSent) EventType() string {
	return "TroopsSent"
}

func (e TroopsSent) AggregateID() string {
	return e.FromVillageID.String()
}
