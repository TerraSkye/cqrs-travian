package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ConquestCompleted)(nil)

func init() {
	cqrs.RegisterEvent(&ConquestCompleted{})
}

// ConquestCompleted records on the attacking village's stream that its
// chief attack (MovementID) took ConqueredVillageID: the party does not
// come home — one chief settled there and the other survivors (Stationed)
// stay as its reinforcement — and the village has used one of its
// expansion slots, as the legacy set exp1-exp3 (Automation
// ::sendunitsComplete).
type ConquestCompleted struct {
	WorldID            uuid.UUID
	MovementID         uuid.UUID
	VillageID          uuid.UUID
	ConqueredVillageID uuid.UUID
	Stationed          support.Troops
	Tick               int64
}

func (e ConquestCompleted) EventType() string {
	return "ConquestCompleted"
}

func (e ConquestCompleted) AggregateID() string {
	return e.VillageID.String()
}
