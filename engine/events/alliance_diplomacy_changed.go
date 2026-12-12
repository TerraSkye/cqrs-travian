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

// AllianceDiplomacyChanged is one step of a diplomacy row (legacy
// diplomacy table: alli1 proposes to alli2, accepted 0/1), recorded on
// the stream of the alliance that acted (AllianceID) about the other one
// (TargetAllianceID). DiplomacyID names the row across both streams;
// ProposerAllianceID is alli1. Status says which step: offered (by the
// proposer), accepted or declined (by the target), cancelled (an offer
// withdrawn by the proposer) or ended (an accepted relation torn down by
// either side). NewRelation is the row's type, or neutral once it is gone.
type AllianceDiplomacyChanged struct {
	WorldID            uuid.UUID
	AllianceID         uuid.UUID
	TargetAllianceID   uuid.UUID
	OldRelation        support.DiplomacyType
	NewRelation        support.DiplomacyType
	DiplomacyID        uuid.UUID
	ProposerAllianceID uuid.UUID
	Status             support.DiplomacyStatus
	ChangedBy          uuid.UUID
	Tick               int64
}

func (e AllianceDiplomacyChanged) EventType() string {
	return "AllianceDiplomacyChanged"
}

func (e AllianceDiplomacyChanged) AggregateID() string {
	return e.AllianceID.String()
}
