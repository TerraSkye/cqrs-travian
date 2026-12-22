package allianz

import (
	"bytes"
	"testing"
	"time"

	"github.com/google/uuid"

	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/alliances/ui"
	"cqrs-travian/engine/slices/player_alliance"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra/activity"
	"cqrs-travian/infra/htmltest"
	"cqrs-travian/screens/golden"
)

// goldenWorld is the world the alliance is in, for its members' activity.
var goldenWorld = uuid.MustParse("00000000-0000-0000-0000-0000000000a1")

// goldenAlliance is the alliance `php-reference state alliance` founds:
// Golden alone in it, the founder with every right, the town's 22
// inhabitants its points, founded at level 3 of the Embassy.
func goldenAlliance(now int64) *alliances.Alliance {
	return &alliances.Alliance{
		AllianceID: uuid.MustParse("00000000-0000-0000-0000-00000000a111"),
		WorldID:    goldenWorld,
		Name:       "Golden Alliance", Tag: "GOLD", LeaderID: golden.PlayerID,
		Members: []alliances.Member{{
			PlayerID: golden.PlayerID, Username: golden.Username, Permissions: support.AllPermissions,
			Title: "Alliance founder", IsLeader: true, Population: 22, Villages: 1, EmbassyLevel: 1,
		}},
		News: []alliances.NewsEntry{{Tick: now, Text: "The alliance has been founded by Golden.", Parts: []alliances.NewsPart{
			{Text: "The alliance has been founded by "}, {Text: golden.Username, PlayerID: golden.PlayerID}, {Text: "."},
		}}},
		MaxMembers: 9, Points: 22, Rank: 1,
	}
}

// TestAllianzMatchesPHP compares Golden's alliance pages with PHP's
// (testdata/php/allianz*.html, after `state alliance`): the overview and
// the attacks, news and options tabs. The forum (s=2) and the chat (s=6)
// have no counterpart here.
func TestAllianzMatchesPHP(t *testing.T) {
	// Golden is fetching the page, so is online, as in PHP.
	activity.Touch(goldenWorld, golden.Username, time.Now())
	for _, c := range []struct{ name, tab string }{
		{"allianz", ""}, {"allianz_attacks", ui.TabAttacks}, {"allianz_news", ui.TabNews}, {"allianz_options", ui.TabOptions},
	} {
		t.Run(c.name, func(t *testing.T) {
			v := golden.Town()
			a := goldenAlliance(v.CurrentTick)
			d := &pageData{
				WorldID: golden.WorldID, Username: golden.Username, Village: v, PlayerID: golden.PlayerID,
				Me:       &player_alliance.ReadModel{Member: true, AllianceID: a.AllianceID, Permissions: support.AllPermissions, Title: "Alliance founder", IsLeader: true},
				Alliance: a, Tab: c.tab, EmbassyLevel: 1,
			}
			var out bytes.Buffer
			if err := page(d).Render(golden.Context(t.Context()), &out); err != nil {
				t.Fatal(err)
			}
			htmltest.CompareGolden(t, "testdata/php/"+c.name+".html", out.String())
		})
	}
}
