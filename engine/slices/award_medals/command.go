/*
Package award_medals hands out the weekly medals (Automation::medals):
the top 10 attackers, defenders and robbers of the week, and the bonus
ribbons for the ones in both top 10s and for the 3rd, 5th and 10th time
in a top 3 or top 10.

# Aggregate

The world's medal stream (events.MedalStream): the medals so far.

# Business Rules

 1. The weekly_medals processor side-loads the week's standings, best
    first, as the statistics rank them (points DESC, newest player first
    on a tie: ORDER BY ap DESC, id DESC LIMIT 10).
 2. Week must follow the last week awarded; another week records nothing,
    so a repeated dispatch is harmless.
 3. Players without points this week get no medal (legacy handed the
    medals of an idle week to the ten newest players, with 0 points).
 4. Medal categories, images and order as legacy: 1 attackers (t2_<place>),
    2 defenders (t3_), 4 robbers (t4_); 5 in the top 10 of both attackers
    and defenders, at most three times (t220_1, t221_1, t222_1, "",
    "twice ", "three times "); 6 attackers, 12 attackers top 10, 7
    defenders, 13 defenders top 10, 9 robbers, 15 robbers top 10 for the
    3rd, 5th and 10th time in that top 3 or top 10 ("Three", "Five",
    "Ten"; t12x_1, t13x_1, t14x_1, t15x_1, t16x_1, t17x_1). A ribbon
    goes with this week's placing: legacy also gave the top 3 ribbon
    again to a player still at that count but placed 4th-10th.
 5. The climbers (categories 3, 8, 14 by population, 10, 11, 16 by rank)
    are not awarded: legacy never counted the population climbed (Rc),
    and the rank climb (clp) is not ported.
 6. The alliances get theirs, numbered apart: attackers (a2_<place>),
    defenders (a3_), robbers (a4_) of the week by the alliances' week
    points, and 5 in the top 10 of both attackers and defenders, at most
    three times (t22x_1); no climbers (a1_, clp), and no 3rd/5th/10th
    time ribbons, as legacy.
 7. MedalsAwarded is recorded every week, without medals too: the weekly
    points start again.
*/
package award_medals

import (
	"context"
	"strconv"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// Interval is the time between two awards (MEDALINTERVAL: a week; not
// scaled by the world's speed).
const Interval = int64(7*24*3600) / support.SecondsPerTick

// Standing is a player's points of the week.
type Standing struct {
	PlayerID uuid.UUID
	Points   int64
}

var _ cqrs.Command = (*Command)(nil)

type Command struct {
	WorldID uuid.UUID
	Week    int
	Tick    int64
	// Attackers, Defenders and Robbers are the week's standings, best
	// first; only the first ten count. The Alliance ones are the
	// alliances' (Standing.PlayerID holds the alliance).
	Attackers, Defenders, Robbers                         []Standing
	AllianceAttackers, AllianceDefenders, AllianceRobbers []Standing
}

func (c Command) CommandType() string { return "award_medals.Command" }

func (c Command) AggregateID() string { return events.MedalStream(c.WorldID).String() }

type state struct {
	week   int
	medals int
	// count is per player and category the medals so far; top3 per
	// player and placing category the placings 1-3.
	count map[uuid.UUID]map[int]int
	top3  map[uuid.UUID]map[int]int
	// allianceMedals numbers the alliance medals; bothTop10 counts an
	// alliance's category 5 ribbons.
	allianceMedals int
	bothTop10      map[uuid.UUID]int
}

func initialState() state {
	return state{count: map[uuid.UUID]map[int]int{}, top3: map[uuid.UUID]map[int]int{}, bothTop10: map[uuid.UUID]int{}}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	if e, ok := envelope.Event.(*events.MedalsAwarded); ok {
		s.week = e.Week
		for _, m := range e.Medals {
			s.medals = max(s.medals, m.ID)
			s.add(m.PlayerID, m.Category, m.Place)
		}
		for _, m := range e.AllianceMedals {
			s.allianceMedals = max(s.allianceMedals, m.ID)
			if m.Category == 5 {
				s.bothTop10[m.AllianceID]++
			}
		}
	}
	return s
}

func (s *state) add(player uuid.UUID, category, place int) {
	if s.count[player] == nil {
		s.count[player], s.top3[player] = map[int]int{}, map[int]int{}
	}
	s.count[player][category]++
	if place >= 1 && place <= 3 {
		s.top3[player][category]++
	}
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if cmd.Week != s.week+1 {
		return nil, nil
	}
	attackers, defenders, robbers := top10(cmd.Attackers), top10(cmd.Defenders), top10(cmd.Robbers)
	var medals []events.Medal
	give := func(player uuid.UUID, category, place int, points, img string) {
		medals = append(medals, events.Medal{ID: s.medals + len(medals) + 1, PlayerID: player, Category: category, Place: place, Points: points, Img: img})
	}
	for _, p := range []struct {
		category int
		img      string
		list     []Standing
	}{{1, "t2_", attackers}, {2, "t3_", defenders}, {4, "t4_", robbers}} {
		for i, st := range p.list {
			give(st.PlayerID, p.category, i+1, strconv.FormatInt(st.Points, 10), p.img+strconv.Itoa(i+1))
		}
	}
	// In the top 10 of both attackers and defenders, at most three times.
	for _, a := range attackers {
		for _, d := range defenders {
			if a.PlayerID != d.PlayerID {
				continue
			}
			if n := s.count[a.PlayerID][5]; n <= 2 {
				give(a.PlayerID, 5, 0, []string{"", "twice ", "three times "}[n], "t22"+strconv.Itoa(n)+"_1")
			}
		}
	}
	// The 3rd, 5th and 10th time in a top 3 and a top 10, this week's
	// placing counted.
	for _, r := range []struct {
		category, top3, top10 int
		top3Img, top10Img     string
		list                  []Standing
	}{
		{1, 6, 12, "t12", "t13", attackers},
		{2, 7, 13, "t14", "t15", defenders},
		{4, 9, 15, "t16", "t17", robbers},
	} {
		for i, st := range r.list {
			if i < 3 {
				if text, n, ok := milestone(s.top3[st.PlayerID][r.category] + 1); ok {
					give(st.PlayerID, r.top3, 0, text, r.top3Img+strconv.Itoa(n)+"_1")
				}
			}
		}
		for _, st := range r.list {
			if text, n, ok := milestone(s.count[st.PlayerID][r.category] + 1); ok {
				give(st.PlayerID, r.top10, 0, text, r.top10Img+strconv.Itoa(n)+"_1")
			}
		}
	}
	return []cqrs.Event{&events.MedalsAwarded{WorldID: cmd.WorldID, Week: cmd.Week, Tick: cmd.Tick, Medals: medals, AllianceMedals: allianceMedals(s, cmd)}}, nil
}

// allianceMedals are the alliances' medals of the week.
func allianceMedals(s state, cmd Command) []events.Medal {
	attackers, defenders, robbers := top10(cmd.AllianceAttackers), top10(cmd.AllianceDefenders), top10(cmd.AllianceRobbers)
	var medals []events.Medal
	give := func(alliance uuid.UUID, category, place int, points, img string) {
		medals = append(medals, events.Medal{ID: s.allianceMedals + len(medals) + 1, AllianceID: alliance, Category: category, Place: place, Points: points, Img: img})
	}
	for _, p := range []struct {
		category int
		img      string
		list     []Standing
	}{{1, "a2_", attackers}, {2, "a3_", defenders}, {4, "a4_", robbers}} {
		for i, st := range p.list {
			give(st.PlayerID, p.category, i+1, strconv.FormatInt(st.Points, 10), p.img+strconv.Itoa(i+1))
		}
	}
	for _, a := range attackers {
		for _, d := range defenders {
			if a.PlayerID == d.PlayerID {
				if n := s.bothTop10[a.PlayerID]; n <= 2 {
					give(a.PlayerID, 5, 0, []string{"", "twice ", "three times "}[n], "t22"+strconv.Itoa(n)+"_1")
				}
			}
		}
	}
	return medals
}

// milestone is the ribbon for the times-th placing: its text and image
// number for the 3rd, 5th and 10th.
func milestone(times int) (string, int, bool) {
	switch times {
	case 3:
		return "Three", 0, true
	case 5:
		return "Five", 1, true
	case 10:
		return "Ten", 2, true
	}
	return "", 0, false
}

// top10 is the first ten standings with points.
func top10(list []Standing) []Standing {
	var top []Standing
	for _, st := range list {
		if st.Points > 0 && len(top) < 10 {
			top = append(top, st)
		}
	}
	return top
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.Any{}))
}
