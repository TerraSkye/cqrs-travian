package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*GoldCompletion)(nil)

func init() {
	cqrs.RegisterEvent(&GoldCompletion{})
}

type GoldCompletion struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
}

func (w GoldCompletion) EventType() string {
	return "GoldCompletion"
}

func (w GoldCompletion) AggregateID() string {
	return w.WorldID.String()
}
