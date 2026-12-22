package karte_detail

import (
	"testing"

	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
)

// A village's report box lists the player's reports on it: on someone
// else's village the attacks and scouting, on the player's own only the
// attacks it defended; at most five, newest first as they come.
func TestReportsOnAVillage(t *testing.T) {
	target, other := uuid.New(), uuid.New()
	on := func(v uuid.UUID) battle_reports.Side { return battle_reports.Side{VillageID: v} }
	attack := battle_reports.Report{ReportID: uuid.New(), AttackerSide: true, AttackerWon: true, Defender: on(target)}
	scout := battle_reports.Report{ReportID: uuid.New(), Scout: true, AttackerSide: true, Defender: on(target)}
	defended := battle_reports.Report{ReportID: uuid.New(), Defender: battle_reports.Side{VillageID: target, Losses: support.Troops{support.Legionnaire: 1}}}
	elsewhere := battle_reports.Report{ReportID: uuid.New(), AttackerSide: true, Defender: on(other)}
	all := []battle_reports.Report{attack, scout, defended, elsewhere}

	ids := func(rs []battle_reports.Report) []uuid.UUID {
		var out []uuid.UUID
		for _, r := range rs {
			out = append(out, r.ReportID)
		}
		return out
	}
	if got := ids(reportsOn(all, target, false)); len(got) != 3 || got[0] != attack.ReportID || got[1] != scout.ReportID || got[2] != defended.ReportID {
		t.Errorf("someone else's village: %v", got)
	}
	if got := ids(reportsOn(all, target, true)); len(got) != 1 || got[0] != defended.ReportID {
		t.Errorf("own village: %v", got)
	}
	many := make([]battle_reports.Report, 8)
	for i := range many {
		many[i] = attack
	}
	if got := reportsOn(many, target, false); len(got) != 5 {
		t.Errorf("%d reports shown, want 5", len(got))
	}
}
