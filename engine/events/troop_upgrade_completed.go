package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TroopUpgradeCompleted)(nil)

func init() {
	cqrs.RegisterEvent(&TroopUpgradeCompleted{})
}

type TroopUpgradeCompleted struct {
	WorldID     uuid.UUID
	VillageID   uuid.UUID
	TroopType   support.TroopType
	UpgradeType support.SmithyUpgradeType // weapon (Blacksmith) or armor (Armoury)
	NewLevel    int
}

func (e TroopUpgradeCompleted) EventType() string {
	return "TroopUpgradeCompleted"
}

func (e TroopUpgradeCompleted) AggregateID() string {
	return e.VillageID.String()
}
