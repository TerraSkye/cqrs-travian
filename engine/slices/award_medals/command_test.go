package award_medals

import (
	"fmt"
	"testing"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// award runs week after week of decide and evolve.
func award(t *testing.T, s state, cmd Command) (state, []events.Medal) {
	t.Helper()
	evts, err := decide(s, cmd)
	if err != nil || len(evts) != 1 {
		t.Fatalf("week %d: %v, %v", cmd.Week, evts, err)
	}
	return evolve(s, &cqrs.Envelope{Event: evts[0]}), evts[0].(*events.MedalsAwarded).Medals
}

func describe(medals []events.Medal, names map[uuid.UUID]string) []string {
	var out []string
	for _, m := range medals {
		out = append(out, fmt.Sprintf("#%d %s c%d p%d %q %s", m.ID, names[m.PlayerID], m.Category, m.Place, m.Points, m.Img))
	}
	return out
}

func TestTheWeeksMedals(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	names := map[uuid.UUID]string{a: "a", b: "b", c: "c"}
	cmd := Command{
		Week:      1,
		Attackers: []Standing{{a, 120}, {b, 40}, {c, 0}},
		Defenders: []Standing{{b, 300}, {a, 10}, {c, 0}},
		Robbers:   []Standing{{c, 0}, {a, 0}, {b, 0}},
	}
	s, medals := award(t, initialState(), cmd)
	want := []string{
		`#1 a c1 p1 "120" t2_1`,
		`#2 b c1 p2 "40" t2_2`,
		`#3 b c2 p1 "300" t3_1`,
		`#4 a c2 p2 "10" t3_2`,
		`#5 a c5 p0 "" t220_1`,
		`#6 b c5 p0 "" t220_1`,
	}
	if got := describe(medals, names); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("week 1:\n got %q\nwant %q", got, want)
	}
	if evts, _ := decide(s, cmd); evts != nil {
		t.Errorf("week 1 again: %v", evts)
	}
	cmd.Week = 2
	s, medals = award(t, s, cmd)
	if got := describe(medals, names); len(got) != 6 || got[0] != `#7 a c1 p1 "120" t2_1` || got[4] != `#11 a c5 p0 "twice " t221_1` {
		t.Errorf("week 2: %q", got)
	}
	// The third week in the attackers' top 3 and top 10.
	cmd.Week = 3
	_, medals = award(t, s, cmd)
	got := describe(medals, names)
	for _, w := range []string{
		`#17 a c5 p0 "three times " t222_1`,
		`#19 a c6 p0 "Three" t120_1`,
		`#20 b c6 p0 "Three" t120_1`,
		`#21 a c12 p0 "Three" t130_1`,
		`#22 b c12 p0 "Three" t130_1`,
		`#23 b c7 p0 "Three" t140_1`,
		`#24 a c7 p0 "Three" t140_1`,
		`#25 b c13 p0 "Three" t150_1`,
		`#26 a c13 p0 "Three" t150_1`,
	} {
		found := false
		for _, g := range got {
			found = found || g == w
		}
		if !found {
			t.Errorf("week 3 lacks %s: %q", w, got)
		}
	}
}

func TestOnlyTheTopTenAndTheirTopThreeRibbon(t *testing.T) {
	var list []Standing
	for i := 0; i < 12; i++ {
		list = append(list, Standing{uuid.New(), int64(100 - i)})
	}
	s := initialState()
	var medals []events.Medal
	for week := 1; week <= 3; week++ {
		// The player 4th in weeks 1-2 is 1st in week 3: its top 3 count is
		// 1, no ribbon; the 3rd of all weeks gets one.
		w := append([]Standing{}, list...)
		if week == 3 {
			w[0], w[3] = w[3], w[0]
		}
		s, medals = award(t, s, Command{Week: week, Robbers: w})
	}
	robbers, ribbons := 0, map[uuid.UUID][]int{}
	for _, m := range medals {
		if m.Category == 4 {
			robbers++
		} else {
			ribbons[m.PlayerID] = append(ribbons[m.PlayerID], m.Category)
		}
	}
	if robbers != 10 {
		t.Errorf("%d robbers of the week, want 10", robbers)
	}
	if fmt.Sprint(ribbons[list[3].PlayerID]) != "[15]" || fmt.Sprint(ribbons[list[2].PlayerID]) != "[9 15]" || ribbons[list[10].PlayerID] != nil {
		t.Errorf("ribbons %v", ribbons)
	}
}

func TestTheAlliancesMedals(t *testing.T) {
	red, blue := uuid.New(), uuid.New()
	names := map[uuid.UUID]string{red: "red", blue: "blue"}
	cmd := Command{
		Week:              1,
		Attackers:         []Standing{{uuid.New(), 5}},
		AllianceAttackers: []Standing{{red, 50}, {blue, 0}},
		AllianceDefenders: []Standing{{blue, 30}, {red, 20}},
		AllianceRobbers:   []Standing{{red, 40}, {blue, -40}},
	}
	evts, _ := decide(initialState(), cmd)
	e := evts[0].(*events.MedalsAwarded)
	var got []string
	for _, m := range e.AllianceMedals {
		got = append(got, fmt.Sprintf("#%d %s c%d p%d %q %s", m.ID, names[m.AllianceID], m.Category, m.Place, m.Points, m.Img))
	}
	want := []string{
		`#1 red c1 p1 "50" a2_1`,
		`#2 blue c2 p1 "30" a3_1`,
		`#3 red c2 p2 "20" a3_2`,
		`#4 red c4 p1 "40" a4_1`,
		`#5 red c5 p0 "" t220_1`,
	}
	if fmt.Sprint(got) != fmt.Sprint(want) || len(e.Medals) != 1 || e.Medals[0].ID != 1 {
		t.Errorf("alliance medals\n got %q\nwant %q\nplayers %+v", got, want, e.Medals)
	}
	s := evolve(initialState(), &cqrs.Envelope{Event: e})
	cmd.Week = 2
	evts, _ = decide(s, cmd)
	if m := evts[0].(*events.MedalsAwarded).AllianceMedals; m[0].ID != 6 || m[4].Points != "twice " {
		t.Errorf("week 2: %+v", m)
	}
}
