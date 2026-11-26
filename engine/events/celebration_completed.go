package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*CelebrationCompleted)(nil)

func init() {
	cqrs.RegisterEvent(&CelebrationCompleted{})
}

// CelebrationCompleted records a celebration's end: the player earns
// CulturePoints.
type CelebrationCompleted struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID
	PlayerID      uuid.UUID
	CelebrationID uuid.UUID
	Type          support.CelebrationType
	CulturePoints int64
}

func (e CelebrationCompleted) EventType() string { return "CelebrationCompleted" }

func (e CelebrationCompleted) AggregateID() string { return e.VillageID.String() }
