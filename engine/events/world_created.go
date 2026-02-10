package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*WorldCreated)(nil)

func init() {
	cqrs.RegisterEvent(&WorldCreated{})
}

type WorldCreated struct {
	WorldID         uuid.UUID
	Name            string
	Seed            int64 // Seed for deterministic world generation
	TicksPerMinute  int   // Default 60 = 1 tick per second real-time
	SpeedMultiplier int   // Game speed multiplier (1x, 2x, 3x, etc.)
	MapSize         int   // Map radius (-MapSize to +MapSize coordinates)
}

func (e WorldCreated) EventType() string {
	return cqrs.TypeName(e)
}

func (e WorldCreated) AggregateID() string {
	return e.WorldID.String()
}
