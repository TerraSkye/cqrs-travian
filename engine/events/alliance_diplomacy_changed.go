package events

import (
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*AllianceDiplomacyChanged)(nil)

func init() {
	cqrs.RegisterEvent(&AllianceDiplomacyChanged{})
}

type AllianceDiplomacyChanged struct {
	WorldID          uuid.UUID
	AllianceID       uuid.UUID
	TargetAllianceID uuid.UUID
	OldRelation      support.DiplomacyType
	NewRelation      support.DiplomacyType
}

func (e AllianceDiplomacyChanged) EventType() string {
	return "AllianceDiplomacyChanged"
}

func (e AllianceDiplomacyChanged) AggregateID() string {
	return e.AllianceID.String()
}
