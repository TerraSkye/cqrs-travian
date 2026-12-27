package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*MedalsAwarded)(nil)

func init() {
	cqrs.RegisterEvent(&MedalsAwarded{})
}

// Medal is a row of the legacy medal table: Category (categorie) 1
// attackers, 2 defenders, 4 robbers of the week at Place (plaats) 1-10;
// 5 in the top 10 of both attackers and defenders; 6/7/9 the 3rd, 5th or
// 10th week in the top 3 of attackers/defenders/robbers, 12/13/15 in
// their top 10. ID numbers the world's medals from 1, for the profile's
// [#ID] BB code. Points is the week's points, or the bonus ribbon's text
// ("Three", "Five", "Ten"; "", "twice ", "three times ").
//
// An alliance medal (allimedal) has AllianceID instead of PlayerID, its
// own numbering, categories 1, 2, 4 (a2_, a3_, a4_<place>) and 5.
type Medal struct {
	ID         int
	PlayerID   uuid.UUID
	AllianceID uuid.UUID
	Category   int
	Place      int
	Points     string
	Img        string // the image under img/t/, without ".jpg"
}

// MedalsAwarded is the weekly medal job (Automation::medals): the week's
// medals, numbered from 1; the weekly points (ap, dp, RR) start again from
// zero.
type MedalsAwarded struct {
	WorldID uuid.UUID
	Week    int
	Tick    int64
	Medals  []Medal
	// AllianceMedals are the alliances' (the second half of the job).
	AllianceMedals []Medal
}

// MedalStream is the world's medal stream: not the world's own, which
// holds every tick.
func MedalStream(worldID uuid.UUID) uuid.UUID {
	return uuid.NewSHA1(worldID, []byte("medals"))
}

func (e MedalsAwarded) EventType() string {
	return "MedalsAwarded"
}

func (e MedalsAwarded) AggregateID() string {
	return MedalStream(e.WorldID).String()
}
