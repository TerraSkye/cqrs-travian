package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TroopUpgradeStarted)(nil)

func init() {
	cqrs.RegisterEvent(&TroopUpgradeStarted{})
}

type TroopUpgradeStarted struct {
	WorldID     uuid.UUID
	VillageID   uuid.UUID
	TroopType   support.TroopType
	UpgradeType support.SmithyUpgradeType // weapon (Blacksmith) or armor (Armoury)
	FromLevel   int
	ToLevel     int
	Cost        support.Resources
	StartTick   int64 // Tick when upgrade started
	EndTick     int64 // Tick when upgrade completes
}

func (e TroopUpgradeStarted) EventType() string {
	return "TroopUpgradeStarted"
}

func (e TroopUpgradeStarted) AggregateID() string {
	return e.VillageID.String()
}
