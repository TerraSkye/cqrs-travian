package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*SettlersTurnedBack)(nil)

func init() {
	cqrs.RegisterEvent(&SettlersTurnedBack{})
}

// SettlersTurnedBack records a party of settlers finding its tile taken
// and turning back to VillageID, the village they left, where they arrive
// at ArrivalTick after the same travel time (Automation
// ::sendSettlersComplete).
type SettlersTurnedBack struct {
	WorldID        uuid.UUID
	MovementID     uuid.UUID
	VillageID      uuid.UUID
	NewVillageID   uuid.UUID
	Troops         support.Troops
	TurnedBackTick int64
	ArrivalTick    int64
}

func (e SettlersTurnedBack) EventType() string {
	return "SettlersTurnedBack"
}

func (e SettlersTurnedBack) AggregateID() string {
	return e.VillageID.String()
}
