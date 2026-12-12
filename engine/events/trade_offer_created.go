package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TradeOfferCreated)(nil)

func init() {
	cqrs.RegisterEvent(&TradeOfferCreated{})
}

// TradeOfferCreated is an offer put on the Marketplace (Market::addOffer):
// Offering holds the one resource offered and Seeking the one wanted; the
// offered amount has left the village's stock and MerchantCount merchants
// are reserved until the offer is accepted or cancelled.
type TradeOfferCreated struct {
	WorldID       uuid.UUID
	OfferID       uuid.UUID
	VillageID     uuid.UUID
	Offering      support.Resources
	Seeking       support.Resources
	MerchantCount int
	CreatedTick   int64 // Tick when offer was created
	ExpiresTick   int64 // Tick when offer expires (unused: the original had no expiry)
	MaxRange      int   // unused: the original limits the transport time, see MaxHours

	PlayerID uuid.UUID
	// MaxHours is the longest transport the offer accepts, in hours of the
	// acceptor's merchants' travel (the legacy "maxtime"); 0 is no limit.
	MaxHours int
	// AllianceOnly restricts the offer to AllianceID's members (the
	// legacy market.alliance column); AllianceID is the offerer's alliance.
	AllianceOnly bool
	AllianceID   uuid.UUID

	// Tick is the world tick this happened at, so a village can settle its
	// production up to it before applying the change (economy.Village).
	Tick int64
}

func (e TradeOfferCreated) EventType() string {
	return "TradeOfferCreated"
}

func (e TradeOfferCreated) AggregateID() string {
	return e.OfferID.String()
}
