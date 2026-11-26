package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ResearchStarted)(nil)

func init() {
	cqrs.RegisterEvent(&ResearchStarted{})
}

type ResearchStarted struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	TroopType support.TroopType
	Cost      support.Resources
	StartTick int64 // Tick when research started
	EndTick   int64 // Tick when research completes
}

func (e ResearchStarted) EventType() string {
	return "ResearchStarted"
}

func (e ResearchStarted) AggregateID() string {
	return e.VillageID.String()
}
