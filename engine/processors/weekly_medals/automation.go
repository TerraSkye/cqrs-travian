// Package weekly_medals hands out the weekly medals of the worlds whose
// week is up (Automation::medals): the week's top 10s from the statistics,
// to award_medals.
package weekly_medals

import (
	"context"

	"cqrs-travian/engine/slices/award_medals"
	"cqrs-travian/engine/slices/medals_due"
	"cqrs-travian/engine/slices/statistics"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus       cqrs.Dispatcher
	top10     cqrs.QueryGateway[statistics.Top10Query, *statistics.Top10ReadModel]
	alliances cqrs.QueryGateway[statistics.AllianceTop10Query, *statistics.AllianceTop10ReadModel]
}

// NewAutomation works off list; waitFor holds the statistics projection
// the standings come from.
func NewAutomation(list *medals_due.TodoList, todoList automation.Dependency, waitFor []automation.Dependency, bus cqrs.Dispatcher, queryBus *cqrs.QueryBus) automation.Definition[infra.Todo[medals_due.World]] {
	p := &processor{
		bus:       bus,
		top10:     cqrs.NewQueryGateway[statistics.Top10Query, *statistics.Top10ReadModel](queryBus),
		alliances: cqrs.NewQueryGateway[statistics.AllianceTop10Query, *statistics.AllianceTop10ReadModel](queryBus),
	}
	return automation.Definition[infra.Todo[medals_due.World]]{
		Name:       "weekly_medals",
		TodoList:   list,
		Projection: todoList,
		WaitFor:    waitFor,
		Work:       infra.Chained(p.execute),
	}
}

func (p *processor) execute(ctx context.Context, t infra.Todo[medals_due.World]) error {
	top, err := p.top10(ctx, statistics.Top10Query{WorldID: t.Item.WorldID})
	if err != nil {
		return err
	}
	allies, err := p.alliances(ctx, statistics.AllianceTop10Query{WorldID: t.Item.WorldID})
	if err != nil {
		return err
	}
	_, err = p.bus.Dispatch(ctx, award_medals.Command{
		WorldID:   t.Item.WorldID,
		Week:      t.Item.Week,
		Tick:      t.Item.DueTick,
		Attackers: standings(top.Attackers, func(r statistics.Row) int64 { return r.WeekAttack }),
		Defenders: standings(top.Defenders, func(r statistics.Row) int64 { return r.WeekDefence }),
		Robbers:   standings(top.Raiders, func(r statistics.Row) int64 { return r.RaidedResources }),

		AllianceAttackers: allianceStandings(allies.Attackers, func(a statistics.Alliance) int64 { return a.WeekAttack }),
		AllianceDefenders: allianceStandings(allies.Defenders, func(a statistics.Alliance) int64 { return a.WeekDefence }),
		AllianceRobbers:   allianceStandings(allies.Robbers, func(a statistics.Alliance) int64 { return a.RaidedResources }),
	})
	return err
}

func standings(rows []statistics.Row, points func(statistics.Row) int64) []award_medals.Standing {
	out := make([]award_medals.Standing, 0, len(rows))
	for _, r := range rows {
		out = append(out, award_medals.Standing{PlayerID: r.PlayerID, Points: points(r)})
	}
	return out
}

func allianceStandings(list []statistics.Alliance, points func(statistics.Alliance) int64) []award_medals.Standing {
	out := make([]award_medals.Standing, 0, len(list))
	for _, a := range list {
		out = append(out, award_medals.Standing{PlayerID: a.AllianceID, Points: points(a)})
	}
	return out
}
