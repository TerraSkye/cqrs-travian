package spieler

import (
	"bytes"
	"testing"
	"time"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/player_medals"
	"cqrs-travian/engine/slices/player_profiles"
	"cqrs-travian/engine/slices/statistics"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"
	"cqrs-travian/screens/layout"
)

// TestOwnProfileMatchesPHP compares Golden's own profile with PHP's
// (testdata/php/spieler.html, spieler.php?uid=6 after `state troops`):
// rank 1, Romans, no alliance, one village of 3 inhabitants.
func TestOwnProfileMatchesPHP(t *testing.T) {
	v := golden.Equipped()
	d := pageData{
		WorldID: golden.WorldID, Username: golden.Username, Village: v, Own: true,
		Player:   statistics.Player{PlayerID: v.PlayerID, Name: golden.Username, Tribe: support.Roman, PopulationRank: 1},
		Villages: []village{{Name: v.Name, TileID: 20200, X: -1, Y: 0, Population: 3, IsCapital: true}},
	}
	var out bytes.Buffer
	if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
		t.Fatal(err)
	}
	htmltest.CompareGolden(t, "testdata/php/spieler.html", out.String())
}

// TestProfileFormsMatchPHP compares the "Change profile" form and the
// overview after saving a profile with PHP's (spieler.php?s=1, and the
// overview after posting birthday 25 Dec 1990, female, Utrecht and the
// two descriptions).
func TestProfileFormsMatchPHP(t *testing.T) {
	v := golden.Village()
	base := pageData{
		WorldID: golden.WorldID, Username: golden.Username, Village: v, Own: true, Now: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
		Player:   statistics.Player{PlayerID: v.PlayerID, Name: golden.Username, Tribe: support.Roman, PopulationRank: 1},
		Villages: []village{{VillageID: v.VillageID, Name: v.Name, TileID: 20200, X: -1, Y: 0, Population: 2, IsCapital: true}},
	}
	edit := base
	edit.Edit = true
	saved := base
	saved.Profile = player_profiles.Profile{BirthYear: 1990, BirthMonth: 12, BirthDay: 25, Gender: 2, Location: "Utrecht", Description: "Big text\nline two", Note: "Small note"}
	for golden_, d := range map[string]pageData{"testdata/php/spieler_edit.html": edit, "testdata/php/spieler_saved.html": saved} {
		t.Run(golden_, func(t *testing.T) {
			var out bytes.Buffer
			if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
				t.Fatal(err)
			}
			htmltest.CompareGolden(t, golden_, out.String())
		})
	}
}

// TestMedalsMatchPHP compares the profile form's medal table and the
// overview's medal images with PHP's after `state medals`
// (spieler_medals_edit.html, spieler_medals.html): the both-top-10 ribbon
// [#2] in the note, the 2nd attacker [#1] once in the description.
func TestMedalsMatchPHP(t *testing.T) {
	v := golden.Village()
	base := pageData{
		WorldID: golden.WorldID, Username: golden.Username, Village: v, Own: true, Now: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
		Player:   statistics.Player{PlayerID: v.PlayerID, Name: golden.Username, Tribe: support.Roman, PopulationRank: 1},
		Villages: []village{{VillageID: v.VillageID, Name: v.Name, TileID: 20200, X: -1, Y: 0, Population: 2, IsCapital: true}},
		Profile:  player_profiles.Profile{Note: "[#2]", Description: "Medal [#1] and [#1]"},
		Medals: []player_medals.Medal{
			{Medal: events.Medal{ID: 2, PlayerID: v.PlayerID, Category: 5, Img: "t220_1"}, Week: 1},
			{Medal: events.Medal{ID: 1, PlayerID: v.PlayerID, Category: 1, Place: 2, Points: "75", Img: "t2_2"}, Week: 1},
		},
	}
	edit := base
	edit.Edit = true
	for golden_, d := range map[string]pageData{"testdata/php/spieler_medals_edit.html": edit, "testdata/php/spieler_medals.html": base} {
		t.Run(golden_, func(t *testing.T) {
			var out bytes.Buffer
			if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
				t.Fatal(err)
			}
			htmltest.CompareGolden(t, golden_, out.String())
		})
	}
}

// TestPreferencesMatchPHP compares the Preferences tab with PHP's
// (spieler.php?s=2 without Plus: the inputs disabled), before and after
// posting the link "Map" to karte.php at number 1, which also shows it
// beside the content as "buy Plus".
func TestPreferencesMatchPHP(t *testing.T) {
	v := golden.Village()
	base := pageData{
		WorldID: golden.WorldID, Username: golden.Username, Village: v, Own: true, Prefs: true,
		Player: statistics.Player{PlayerID: v.PlayerID, Name: golden.Username, Tribe: support.Roman, PopulationRank: 1},
	}
	saved := base
	saved.Links = []events.DirectLink{{Pos: 1, Name: "Map", URL: "karte.php"}}
	for golden_, d := range map[string]pageData{"testdata/php/spieler_prefs.html": base, "testdata/php/spieler_prefs_saved.html": saved} {
		t.Run(golden_, func(t *testing.T) {
			ctx := golden.Context(t.Context())
			if len(d.Links) > 0 {
				ctx = layout.WithChrome(ctx, layout.Chrome{Unread: layout.Unread{Messages: true}, PlayerID: golden.PlayerID, Hour: golden.Noon(), Links: d.Links})
			}
			var out bytes.Buffer
			if err := page(d).Render(ctx, &out); err != nil {
				t.Fatal(err)
			}
			htmltest.CompareGolden(t, golden_, out.String())
		})
	}
}
