package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TroopsTurnedBack)(nil)

func init() {
	cqrs.RegisterEvent(&TroopsTurnedBack{})
}

// TroopsTurnedBack records a party its village called back within 90
// seconds of sending it (build.php's mode=troops&cancel=1): the movement
// never reaches ToVillageID and walks home as long as it had walked, to
// be back at ReturnTick.
type TroopsTurnedBack struct {
	WorldID     uuid.UUID
	MovementID  uuid.UUID
	VillageID   uuid.UUID // the village that sent it
	ToVillageID uuid.UUID // where it was going
	Troops      support.Troops
	ReturnTick  int64
	Tick        int64
}

func (e TroopsTurnedBack) EventType() string {
	return "TroopsTurnedBack"
}

func (e TroopsTurnedBack) AggregateID() string {
	return e.VillageID.String()
}
