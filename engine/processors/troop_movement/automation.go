// Package troop_movement completes troop movements: reinforcements are
// stationed on arrival, attacks and raids are fought, and the survivors
// are brought home.
package troop_movement

import (
	"context"
	"cqrs-travian/engine/slices/send_troops"
	"cqrs-travian/engine/slices/troop_arrival"
	"cqrs-travian/engine/slices/troops_en_route"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus cqrs.Dispatcher
}

func NewAutomation(list *troops_en_route.TodoList, todoList automation.Dependency, bus cqrs.Dispatcher) automation.Definition[infra.Todo[troops_en_route.Movement]] {
	p := &processor{bus: bus}
	return automation.Definition[infra.Todo[troops_en_route.Movement]]{
		Name:       "troop_movement",
		TodoList:   list,
		Projection: todoList,
		Work:       infra.Chained(p.execute),
	}
}

func (p *processor) execute(ctx context.Context, t infra.Todo[troops_en_route.Movement]) error {
	m := t.Item
	if m.Phase == troops_en_route.Returning {
		_, err := p.bus.Dispatch(ctx, send_troops.ReturnCommand{WorldID: m.WorldID, VillageID: m.FromVillageID, MovementID: m.MovementID, Troops: m.Troops, Resources: m.Resources})
		return err
	}
	if m.MovementType == support.MovementReinforce {
		_, err := p.bus.Dispatch(ctx, troop_arrival.ReinforceCommand{WorldID: m.WorldID, VillageID: m.ToVillageID, MovementID: m.MovementID, FromVillageID: m.FromVillageID, FromPlayerID: m.FromPlayerID, Troops: m.Troops})
		return err
	}
	_, err := p.bus.Dispatch(ctx, troop_arrival.ResolveBattleCommand{
		WorldID:         m.WorldID,
		VillageID:       m.ToVillageID,
		MovementID:      m.MovementID,
		AttackerVillage: m.FromVillageID,
		AttackerPlayer:  m.FromPlayerID,
		AttackerTribe:   m.AttackerTribe,
		Attacker:        support.Army{Troops: m.Troops, WeaponLevels: m.WeaponLevels},
		AttackerPop:     m.AttackerPop,
		BreweryLevel:    m.BreweryLevel,
		Raid:            m.MovementType == support.MovementRaid,
		CatapultTarget:  m.CatapultTarget,
		CurrentTick:     m.CurrentTick,
	})
	return err
}
