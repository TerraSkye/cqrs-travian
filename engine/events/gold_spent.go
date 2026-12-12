package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*GoldSpent)(nil)

func init() {
	cqrs.RegisterEvent(&GoldSpent{})
}

// GoldSpent debits gold from the player. It is appended on the stream of
// the command that spent it (the player's for Plus activations, the
// village's for finishing constructions and NPC trades); the gold_balance
// read model sums them per PlayerID from the global log.
type GoldSpent struct {
	WorldID   uuid.UUID
	PlayerID  uuid.UUID
	VillageID uuid.UUID // the village it was spent in, if any
	Amount    int
	Purpose   string
	Tick      int64
}

func (e GoldSpent) EventType() string {
	return "GoldSpent"
}

func (e GoldSpent) AggregateID() string {
	return e.PlayerID.String()
}
