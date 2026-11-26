package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*CulturePointsEarned)(nil)

func init() {
	cqrs.RegisterEvent(&CulturePointsEarned{})
}

// CulturePointsEarned records the culture points a player's villages earned
// up to TickCount, paid out in whole points; Carry is what was earned but
// not yet paid, in point-seconds (0 to 86399).
type CulturePointsEarned struct {
	WorldID   uuid.UUID
	PlayerID  uuid.UUID
	Amount    int64
	Carry     int64
	TickCount int64
}

func (e CulturePointsEarned) EventType() string { return "CulturePointsEarned" }

func (e CulturePointsEarned) AggregateID() string { return e.PlayerID.String() }
