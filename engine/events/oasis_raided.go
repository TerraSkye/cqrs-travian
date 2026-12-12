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

// OasisRaided is an oasis's side of a raid (the BattleResolved before it
// has the fight): the animals the raiders killed and the stock they took,
// and what the oasis holds afterwards, the checkpoint the regrowth and
// the production count from.
type OasisRaided struct {
	WorldID         uuid.UUID
	OasisID         uuid.UUID
	BattleID        uuid.UUID
	MovementID      uuid.UUID
	AttackerVillage uuid.UUID
	AttackerPlayer  uuid.UUID
	AnimalsKilled   support2.Troops
	ResourcesLooted support2.Resources
	Animals         support2.Troops    // left after the raid
	Stock           support2.Resources // left after the raid
	Tick            int64
}

func (e OasisRaided) EventType() string {
	return "OasisRaided"
}

func (e OasisRaided) AggregateID() string {
	return e.OasisID.String()
}
