package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*TroopsDisbanded)(nil)

func init() {
	cqrs.RegisterEvent(&TroopsDisbanded{})
}

type TroopsDisbanded struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	Troops    support.Troops
}

func (e TroopsDisbanded) EventType() string {
	return "TroopsDisbanded"
}

func (e TroopsDisbanded) AggregateID() string {
	return e.VillageID.String()
}
