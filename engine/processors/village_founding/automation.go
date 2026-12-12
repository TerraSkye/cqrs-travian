// Package village_founding founds the villages whose settlers have
// arrived: it works off settlers_en_route and sends found_village's
// SettleCommand for each party, with the tile's layout, as
// Automation::sendSettlersComplete did; a party whose tile is taken is
// turned back (TurnBackCommand) and, once home, put back in its village
// (ReturnCommand), as the legacy's return movement did.
package village_founding

import (
	"context"
	"cqrs-travian/engine/slices/found_village"
	"cqrs-travian/engine/slices/settlers_en_route"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"

	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus  cqrs.Dispatcher
	tile cqrs.QueryGateway[world_map.TileQuery, *world_map.TileReadModel]
}

// NewAutomation works off list, founding a village for every party that
// arrived: AnnounceCommand on the world, then SettleCommand for the village.
// It reads the world map, so waitFor lists that projection.
func NewAutomation(list *settlers_en_route.TodoList, todoList automation.Dependency, waitFor []automation.Dependency, bus cqrs.Dispatcher, queryBus *cqrs.QueryBus) automation.Definition[infra.Todo[settlers_en_route.Party]] {
	p := &processor{
		bus:  bus,
		tile: cqrs.NewQueryGateway[world_map.TileQuery, *world_map.TileReadModel](queryBus),
	}
	return automation.Definition[infra.Todo[settlers_en_route.Party]]{
		Name:       "village_founding",
		TodoList:   list,
		Projection: todoList,
		WaitFor:    waitFor,
		Work:       infra.Chained(p.execute),
	}
}

func (p *processor) execute(ctx context.Context, t infra.Todo[settlers_en_route.Party]) error {
	party := t.Item
	if party.Phase == settlers_en_route.Returning {
		_, err := p.bus.Dispatch(ctx, found_village.ReturnCommand{WorldID: party.WorldID, VillageID: party.SourceVillageID, MovementID: party.MovementID, CurrentTick: party.CurrentTick})
		return err
	}
	tile, err := p.tile(ctx, world_map.TileQuery{WorldID: party.WorldID, X: party.Target.X(), Y: party.Target.Y()})
	if err != nil {
		return err
	}
	if !tile.IsVillage || tile.Occupied {
		// The tile is taken: the settlers go home (Automation
		// ::sendSettlersComplete's return movement).
		_, err := p.bus.Dispatch(ctx, found_village.TurnBackCommand{WorldID: party.WorldID, VillageID: party.SourceVillageID, MovementID: party.MovementID, CurrentTick: party.CurrentTick})
		return err
	}
	if _, err := p.bus.Dispatch(ctx, found_village.AnnounceCommand{
		WorldID:         party.WorldID,
		VillageID:       party.NewVillageID,
		PlayerID:        party.PlayerID,
		SourceVillageID: party.SourceVillageID,
		Name:            party.Username + "'s new village",
		Coordinate:      tile.Coordinate,
	}); err != nil {
		return err
	}
	_, err = p.bus.Dispatch(ctx, found_village.SettleCommand{
		WorldID:         party.WorldID,
		VillageID:       party.NewVillageID,
		PlayerID:        party.PlayerID,
		SourceVillageID: party.SourceVillageID,
		Name:            party.Username + "'s new village",
		Coordinate:      tile.Coordinate,
		Tribe:           party.Tribe,
		Speed:           party.Speed,
		Layout:          support.ResourceFieldLayout(int(tile.Tile.LayoutID())),
		CurrentTick:     party.CurrentTick,
	})
	return err
}
