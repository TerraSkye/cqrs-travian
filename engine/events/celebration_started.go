package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*CelebrationStarted)(nil)

func init() {
	cqrs.RegisterEvent(&CelebrationStarted{})
}

// CelebrationStarted records a Town Hall celebration that ends at EndTick
// and then earns the player CulturePoints.
type CelebrationStarted struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID
	PlayerID      uuid.UUID
	CelebrationID uuid.UUID
	Type          support.CelebrationType
	Cost          support.Resources
	CulturePoints int64
	StartTick     int64
	EndTick       int64
}

func (e CelebrationStarted) EventType() string { return "CelebrationStarted" }

func (e CelebrationStarted) AggregateID() string { return e.VillageID.String() }
