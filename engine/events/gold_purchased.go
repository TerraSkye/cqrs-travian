package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*GoldPurchased)(nil)

func init() {
	cqrs.RegisterEvent(&GoldPurchased{})
}

type GoldPurchased struct {
	WorldID       uuid.UUID
	PlayerID      uuid.UUID
	Amount        int
	TransactionID string
}

func (e GoldPurchased) EventType() string {
	return cqrs.TypeName(e)
}

func (e GoldPurchased) AggregateID() string {
	return e.PlayerID.String()
}
