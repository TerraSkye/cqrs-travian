package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*PlayerProfileChanged)(nil)

func init() {
	cqrs.RegisterEvent(&PlayerProfileChanged{})
}

// PlayerProfileChanged is the player's profile as saved on spieler.php?s=1
// (Profile::updateProfile, Database::submitProfile): birthday, gender,
// location and the two descriptions.
type PlayerProfileChanged struct {
	WorldID  uuid.UUID
	PlayerID uuid.UUID

	BirthYear, BirthMonth, BirthDay int // 0 for not given
	Gender                          int // 0 n/a, 1 male, 2 female
	Location                        string
	// Description is the large text beside the details (users.desc2, the
	// form's be1), Note the one under them (users.desc1, be2).
	Description string
	Note        string
}

func (e PlayerProfileChanged) EventType() string {
	return "PlayerProfileChanged"
}

func (e PlayerProfileChanged) AggregateID() string {
	return e.PlayerID.String()
}
