package events

import (
	support2 "cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*BattleResolved)(nil)

func init() {
	cqrs.RegisterEvent(&BattleResolved{})
}

type BattleResolved struct {
	WorldID              uuid.UUID
	BattleID             uuid.UUID
	AttackID             uuid.UUID
	AttackerVillage      uuid.UUID
	DefenderVillage      uuid.UUID
	AttackerTroopsBefore support2.Troops
	AttackerTroopsAfter  support2.Troops
	DefenderTroopsBefore support2.Troops
	DefenderTroopsAfter  support2.Troops
	AttackerWon          bool
	ResourcesLooted      support2.Resources
	WallDamage           int
	BuildingDamage       map[int]int // slot → levels lost
	LoyaltyChange        int

	// MovementID is the attack's movement, Raid whether it was a raid,
	// AttackerPlayer who attacked, and ReinforcementLosses what each
	// stationed reinforcement (by its movement) lost; the survivors start
	// home at ResolvedTick.
	MovementID          uuid.UUID
	AttackerPlayer      uuid.UUID
	Raid                bool
	ReinforcementLosses map[uuid.UUID]support2.Troops
	ResolvedTick        int64

	// CatapultTargets are the slots the catapults hit (one per row), and
	// CatapultRolls the side-loaded rolls that picked them where the
	// target was random or missing.
	CatapultTargets []int
	CatapultRolls   []int

	// ChiefOutcome is what the chiefs achieved; LoyaltyRolls are the
	// side-loaded rolls of the surviving chiefs that lowered the loyalty
	// from LoyaltyBefore to LoyaltyAfter. Conquered means the village
	// changed hands: the survivors stay there (minus one chief) instead
	// of returning.
	ChiefOutcome  support2.ChiefOutcome
	LoyaltyRolls  []int
	LoyaltyBefore int
	LoyaltyAfter  int
	Conquered     bool
}

func (e BattleResolved) EventType() string {
	return "BattleResolved"
}

func (e BattleResolved) AggregateID() string {
	return e.BattleID.String()
}
