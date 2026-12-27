// Package bot_decisions plays the bot players: it works off bot_players,
// reads the village as its player would see it (village_overview), lets
// the bot's profile decide (bots.Builder) and sends what it decided
// through the command bus, as the build page would.
package bot_decisions

import (
	"context"
	"errors"
	"time"

	"cqrs-travian/engine/bots"
	"cqrs-travian/engine/slices/bot_players"
	"cqrs-travian/engine/slices/queue_building"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

// Pace is how long a bot that decided to wait (or whose command was
// refused) waits before it looks at the village again: the todo list's
// lease. When it looks after a job or on joining is in game time, the
// todo list's NextTick (bots.ReactionTicks).
const Pace = 15 * time.Second

// VillageQuery reads a village as village_overview serves it.
type VillageQuery func(ctx context.Context, q village_overview.Query) (*village_overview.ReadModel, error)

type processor struct {
	bus        cqrs.Dispatcher
	getVillage VillageQuery
}

func NewAutomation(list *bot_players.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher, getVillage VillageQuery, waitFor ...automation.Dependency) automation.Definition[infra.Todo[bot_players.Village]] {
	p := &processor{bus: bus, getVillage: getVillage}
	return automation.Definition[infra.Todo[bot_players.Village]]{
		Name:       "bot_decisions",
		TodoList:   list,
		Projection: todoList,
		WaitFor:    waitFor,
		Lease:      Pace,
		Work:       infra.Chained(p.execute),
	}
}

func (p *processor) execute(ctx context.Context, t infra.Todo[bot_players.Village]) error {
	v := t.Item
	read, err := p.getVillage(ctx, village_overview.Query{VillageID: v.VillageID})
	if errors.Is(err, village_overview.ErrVillageNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	village := read.Data
	if village.PlayerID != v.PlayerID {
		return nil // conquered meanwhile
	}
	var job bots.Job
	var ok bool
	switch v.Profile {
	case bots.ProfileBuilder:
		job, ok = bots.Builder(village)
	}
	if !ok {
		return nil
	}
	_, err = p.bus.Dispatch(ctx, queue_building.Command{
		WorldID:         village.WorldID,
		VillageID:       village.VillageID,
		PlayerID:        village.PlayerID,
		QueueID:         uuid.New(),
		Slot:            job.Slot,
		BuildingType:    job.Type,
		CurrentTick:     village.CurrentTick,
		ProductionBonus: village.Bonus,
	})
	// A refusal (the read model behind the village's stream, say) is the
	// bot's to retry after Pace, not an error of the automation.
	_ = err
	return nil
}
