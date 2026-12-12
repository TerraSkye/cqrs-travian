package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*GoldCompletion)(nil)

func init() {
	cqrs.RegisterEvent(&GoldCompletion{})
}

// GoldCompletion records that the player paid gold to complete every
// building job in the village's queue at once (Building::finishAll). The
// BuildingCompleted events for the jobs come with it on the village's
// stream.
type GoldCompletion struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	PlayerID  uuid.UUID
	QueueIDs  []uuid.UUID // the jobs completed
	GoldSpent int
	Tick      int64
}

func (w GoldCompletion) EventType() string {
	return "GoldCompletion"
}

func (w GoldCompletion) AggregateID() string {
	return w.VillageID.String()
}
