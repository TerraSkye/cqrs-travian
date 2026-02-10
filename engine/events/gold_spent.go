package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*GoldSpent)(nil)

func init() {
	cqrs.RegisterEvent(&GoldSpent{})
}

type GoldSpent struct {
	WorldID   uuid.UUID
	PlayerID  uuid.UUID
	VillageID uuid.UUID
	Amount    int
	Purpose   string
}

func (e GoldSpent) EventType() string {
	return cqrs.TypeName(e)
}

func (e GoldSpent) AggregateID() string {
	return e.PlayerID.String()
}
