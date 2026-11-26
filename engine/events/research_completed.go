package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*ResearchCompleted)(nil)

func init() {
	cqrs.RegisterEvent(&ResearchCompleted{})
}

type ResearchCompleted struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	TroopType support.TroopType
}

func (e ResearchCompleted) EventType() string {
	return "ResearchCompleted"
}

func (e ResearchCompleted) AggregateID() string {
	return e.VillageID.String()
}
