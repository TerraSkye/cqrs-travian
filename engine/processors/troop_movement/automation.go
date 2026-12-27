// Package troop_movement moves the troops on their way: it works off
// troops_en_route and, for each party that is due, sends the arrival
// command (reinforce, scout, or fight a battle), the return home, or the
// record of a conquest, as Automation::sendunitsComplete,
// sendreinfunitsComplete and sendreturnunitsComplete did. It rolls the
// random values the battle needs (where the catapults land, what each
// chief takes off the loyalty) and side-loads them into the command, so
// the aggregate stays deterministic and the event keeps the roll. The
// attacker's culture points, which a conquest needs, are read from the
// culture_points read model at the same time, and the defender's Plus
// production bonus, which the stock the loot comes from needs, from
// plus_features. A raid reaching an unoccupied oasis spawns the oasis
// first (spawn_oasis, idempotent, with the animals rolled from the world's
// seed and the tile the world_map tile query gives) and then fights it
// (resolve_oasis_raid).
package troop_movement

import (
	"context"
	"cqrs-travian/engine/slices/culture_points"
	"cqrs-travian/engine/slices/plus_features"
	"cqrs-travian/engine/slices/resolve_oasis_raid"
	"cqrs-travian/engine/slices/send_troops"
	"cqrs-travian/engine/slices/spawn_oasis"
	"cqrs-travian/engine/slices/troop_arrival"
	"cqrs-travian/engine/slices/troops_en_route"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"errors"
	"fmt"
	"math/rand/v2"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

type processor struct {
	bus     cqrs.Dispatcher
	roll    func(n int) int // a roll from 0 to n-1
	culture func(ctx context.Context, playerID uuid.UUID) (int64, error)
	bonus   func(ctx context.Context, playerID uuid.UUID) ([4]int, error)
	tile    func(ctx context.Context, worldID uuid.UUID, x, y int) (*world_map.TileReadModel, error)
}

// NewAutomation works off list. It reads the attacker's culture points
// from culture_points, the defender's production bonus from
// plus_features and an oasis target's tile from world_map, so waitFor
// lists those projections.
func NewAutomation(list *troops_en_route.TodoList, todoList automation.Dependency, waitFor []automation.Dependency, bus cqrs.Dispatcher, queryBus *cqrs.QueryBus) automation.Definition[infra.Todo[troops_en_route.Movement]] {
	getCulture := cqrs.NewQueryGateway[culture_points.Query, *culture_points.ReadModel](queryBus)
	getFeatures := cqrs.NewQueryGateway[plus_features.Query, *plus_features.ReadModel](queryBus)
	getTile := cqrs.NewQueryGateway[world_map.TileQuery, *world_map.TileReadModel](queryBus)
	p := &processor{bus: bus, roll: rand.IntN, tile: func(ctx context.Context, worldID uuid.UUID, x, y int) (*world_map.TileReadModel, error) {
		return getTile(ctx, world_map.TileQuery{WorldID: worldID, X: x, Y: y})
	}, culture: func(ctx context.Context, playerID uuid.UUID) (int64, error) {
		rm, err := getCulture(ctx, culture_points.Query{PlayerID: playerID})
		if errors.Is(err, culture_points.ErrUnknownPlayer) {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		return rm.Total, nil
	}, bonus: func(ctx context.Context, playerID uuid.UUID) ([4]int, error) {
		rm, err := getFeatures(ctx, plus_features.Query{PlayerID: playerID})
		if err != nil {
			return [4]int{}, err
		}
		return rm.Data.ProductionBonus(), nil
	}}
	return automation.Definition[infra.Todo[troops_en_route.Movement]]{
		Name:       "troop_movement",
		TodoList:   list,
		Projection: todoList,
		WaitFor:    waitFor,
		Work:       infra.Chained(p.execute),
	}
}

func (p *processor) execute(ctx context.Context, t infra.Todo[troops_en_route.Movement]) error {
	m := t.Item
	switch m.Phase {
	case troops_en_route.Returning:
		_, err := p.bus.Dispatch(ctx, send_troops.ReturnCommand{WorldID: m.WorldID, VillageID: m.FromVillageID, MovementID: m.MovementID, Troops: m.Troops, Resources: m.Resources, Recalled: m.Recalled, CurrentTick: m.CurrentTick})
		return err
	case troops_en_route.Conquered:
		_, err := p.bus.Dispatch(ctx, send_troops.RecordConquestCommand{WorldID: m.WorldID, VillageID: m.FromVillageID, MovementID: m.MovementID, ConqueredVillageID: m.ToVillageID, Stationed: m.Troops, CurrentTick: m.CurrentTick})
		return err
	}
	if m.TargetIsOasis {
		return p.raidOasis(ctx, m)
	}
	switch m.MovementType {
	case support.MovementReinforce:
		_, err := p.bus.Dispatch(ctx, troop_arrival.ReinforceCommand{WorldID: m.WorldID, VillageID: m.ToVillageID, MovementID: m.MovementID, FromVillageID: m.FromVillageID, FromPlayerID: m.FromPlayerID, Troops: m.Troops, CurrentTick: m.CurrentTick})
		return err
	}
	bonus, err := p.defenderBonus(ctx, m.DefenderPlayerID)
	if err != nil {
		return err
	}
	if m.MovementType == support.MovementSpy {
		_, err := p.bus.Dispatch(ctx, troop_arrival.ScoutCommand{
			WorldID:                 m.WorldID,
			VillageID:               m.ToVillageID,
			MovementID:              m.MovementID,
			AttackerVillage:         m.FromVillageID,
			AttackerPlayer:          m.FromPlayerID,
			AttackerTribe:           m.AttackerTribe,
			Attacker:                support.Army{Troops: m.Troops, WeaponLevels: m.WeaponLevels},
			AttackerPop:             m.AttackerPop,
			BreweryLevel:            m.BreweryLevel,
			DefenderPop:             m.DefenderPop,
			DefenderProductionBonus: bonus,
			Option:                  m.ScoutOption,
			CurrentTick:             m.CurrentTick,
		})
		return err
	}
	var culture int64
	if p.culture != nil && hasChief(m.Troops) {
		if culture, err = p.culture(ctx, m.FromPlayerID); err != nil {
			return err
		}
	}
	_, err = p.bus.Dispatch(ctx, troop_arrival.ResolveBattleCommand{
		WorldID:                    m.WorldID,
		VillageID:                  m.ToVillageID,
		MovementID:                 m.MovementID,
		AttackerVillage:            m.FromVillageID,
		AttackerPlayer:             m.FromPlayerID,
		AttackerTribe:              m.AttackerTribe,
		Attacker:                   support.Army{Troops: m.Troops, WeaponLevels: m.WeaponLevels},
		AttackerPop:                m.AttackerPop,
		BreweryLevel:               m.BreweryLevel,
		Raid:                       m.MovementType == support.MovementRaid,
		CatapultTarget:             m.CatapultTarget,
		CatapultTarget2:            m.CatapultTarget2,
		TwoCatapultRows:            m.TwoCatapultRows,
		CatapultRolls:              []int{p.roll(1 << 30), p.roll(1 << 30)},
		LoyaltyRolls:               p.loyaltyRolls(m),
		AttackerCelebrating:        m.AttackerCelebrating,
		AttackerCulturePoints:      culture,
		AttackerVillages:           m.AttackerVillages,
		AttackerFreeExpansionSlots: m.AttackerFreeExpansionSlots,
		DefenderPop:                m.DefenderPop,
		DefenderVillages:           m.DefenderVillages,
		DefenderProductionBonus:    bonus,
		CurrentTick:                m.CurrentTick,
	})
	return err
}

// raidOasis spawns the oasis the raid reached, if no raid did before,
// and fights it: the animals are rolled from the world's seed and the
// tile (support.InitialOasisAnimals), so the tile page showed the same.
func (p *processor) raidOasis(ctx context.Context, m troops_en_route.Movement) error {
	if p.tile == nil {
		return errors.New("troop_movement: no tile lookup for an oasis raid")
	}
	tile, err := p.tile(ctx, m.WorldID, m.ToX, m.ToY)
	if err != nil {
		return err
	}
	if !tile.IsOasis || tile.OasisID != m.ToVillageID {
		return fmt.Errorf("troop_movement: movement %s targets %d|%d, which is not the oasis %s", m.MovementID, m.ToX, m.ToY, m.ToVillageID)
	}
	if _, err := p.bus.Dispatch(ctx, spawn_oasis.Command{
		WorldID:     m.WorldID,
		OasisID:     tile.OasisID,
		TileID:      tile.TileID,
		X:           tile.Coordinate.X(),
		Y:           tile.Coordinate.Y(),
		Layout:      tile.Tile.LayoutID(),
		Speed:       tile.Speed,
		Animals:     support.InitialOasisAnimals(tile.Tile.LayoutID(), tile.Seed, tile.TileID),
		CurrentTick: m.CurrentTick,
	}); err != nil {
		return err
	}
	_, err = p.bus.Dispatch(ctx, resolve_oasis_raid.Command{
		WorldID:         m.WorldID,
		OasisID:         tile.OasisID,
		MovementID:      m.MovementID,
		AttackerVillage: m.FromVillageID,
		AttackerPlayer:  m.FromPlayerID,
		AttackerTribe:   m.AttackerTribe,
		Attacker:        support.Army{Troops: m.Troops, WeaponLevels: m.WeaponLevels},
		AttackerPop:     m.AttackerPop,
		BreweryLevel:    m.BreweryLevel,
		CurrentTick:     m.CurrentTick,
	})
	return err
}

// defenderBonus is the defending player's Plus production bonus, none
// without a lookup (tests) or a player.
func (p *processor) defenderBonus(ctx context.Context, playerID uuid.UUID) ([4]int, error) {
	if p.bonus == nil || playerID == uuid.Nil {
		return [4]int{}, nil
	}
	return p.bonus(ctx, playerID)
}

// hasChief reports whether the party carries a chief, the only case the
// culture points matter.
func hasChief(troops support.Troops) bool {
	for tt, n := range troops {
		if n > 0 && support.IsChief(tt) {
			return true
		}
	}
	return false
}

// loyaltyRolls rolls one loyalty reduction per chief in the party, in the
// attacker tribe's range (Automation::sendunitsComplete rand(20, 30) for
// Romans, rand(20, 25) otherwise); the battle uses as many as survive.
func (p *processor) loyaltyRolls(m troops_en_route.Movement) []int {
	lo, hi := support.ChiefLoyaltyRange(m.AttackerTribe)
	var rolls []int
	for tt, n := range m.Troops {
		if !support.IsChief(tt) {
			continue
		}
		for i := int64(0); i < n; i++ {
			rolls = append(rolls, lo+p.roll(hi-lo+1))
		}
	}
	return rolls
}
