package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*GoldPurchased)(nil)

func init() {
	cqrs.RegisterEvent(&GoldPurchased{})
}

// GoldPurchased credits gold to the player: the verified result of a
// purchase outside the game (side-loaded), or a debug grant.
type GoldPurchased struct {
	WorldID       uuid.UUID
	PlayerID      uuid.UUID
	Amount        int
	TransactionID string
	Package       string // the shop package, if any
	Tick          int64
}

func (e GoldPurchased) EventType() string {
	return "GoldPurchased"
}

func (e GoldPurchased) AggregateID() string {
	return e.PlayerID.String()
}
