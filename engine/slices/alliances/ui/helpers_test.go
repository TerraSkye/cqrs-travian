package ui

import (
	"strings"
	"testing"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/player_medals"
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
)

// The diplomacy codes in the notice and description (medal.php): the
// first of each replaced, the notice first; war lists the own
// declarations not yet accepted too; then the medals.
func TestProfileTexts(t *testing.T) {
	me, friend, foe, asked := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	a := &alliances.Alliance{
		AllianceID:  me,
		Notice:      "[ally] and [ally]\n[#1]",
		Description: "<b>[diplomatie]</b>",
		Diplomacy: []alliances.Relation{
			{ProposerID: friend, TargetID: me, ProposerTag: "F&F", Type: support.DiplomacyAlly, Status: support.DiplomacyAccepted},
			{ProposerID: me, TargetID: foe, TargetTag: "FOE", Type: support.DiplomacyWar, Status: support.DiplomacyOffered},
			{ProposerID: asked, TargetID: me, ProposerTag: "ASK", Type: support.DiplomacyNAP, Status: support.DiplomacyOffered},
		},
	}
	medals := []player_medals.Medal{{Medal: events.Medal{ID: 1, AllianceID: me, Category: 1, Place: 1, Points: "5", Img: "a2_1"}, Week: 1}}
	notice, desc := profileTexts("/w", a, medals)
	friendLink := `<a href="/w/allianz?aid=` + friend.String() + `">F&amp;F</a><br> `
	if want := "Confederacies<br>" + friendLink + " and [ally]<br />\n<img src=\"/assets/gpack/travian_default/img/t/a2_1.jpg\""; !strings.HasPrefix(notice, want) {
		t.Errorf("notice\n got %q\nwant %q…", notice, want)
	}
	want := "&lt;b&gt;Confederacies<br>" + friendLink + "<br>NAPs<br>-<br><br>At war with<br>" + `<a href="/w/allianz?aid=` + foe.String() + `">FOE</a><br> ` + "&lt;/b&gt;"
	if desc != want {
		t.Errorf("description\n got %q\nwant %q", desc, want)
	}
}
