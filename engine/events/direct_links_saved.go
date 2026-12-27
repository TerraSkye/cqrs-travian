package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*DirectLinksSaved)(nil)

func init() {
	cqrs.RegisterEvent(&DirectLinksSaved{})
}

// DirectLinksSaved is the player's list of direct links as saved on
// spieler.php?s=2 (preference.tpl, the links table): the Plus account's
// own links beside the content (links.tpl). The list replaces the one
// saved before.
type DirectLinksSaved struct {
	WorldID  uuid.UUID
	PlayerID uuid.UUID
	Links    []DirectLink // by position
}

// DirectLink is one link: its position (the form's "No."), name and
// target; a target ending in "*" opens in a new window.
type DirectLink struct {
	Pos  int
	Name string
	URL  string
}

func (e DirectLinksSaved) EventType() string {
	return "DirectLinksSaved"
}

func (e DirectLinksSaved) AggregateID() string {
	return e.PlayerID.String()
}
