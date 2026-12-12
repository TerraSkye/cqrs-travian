package troop_movement

import (
	"context"
	"cqrs-travian/engine/slices/resolve_oasis_raid"
	"cqrs-travian/engine/slices/send_troops"
	"cqrs-travian/engine/slices/spawn_oasis"
	"cqrs-travian/engine/slices/troop_arrival"
	"cqrs-travian/engine/slices/troops_en_route"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/world"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

type recorder struct{ commands []cqrs.Command }

func (r *recorder) Dispatch(_ context.Context, cmd cqrs.Command) (cqrs.AppendResult, error) {
	r.commands = append(r.commands, cmd)
	return cqrs.AppendResult{}, nil
}

func TestTheProcessorRollsForTheBattle(t *testing.T) {
	bus := &recorder{}
	p := &processor{bus: bus, roll: func(n int) int { return n - 1 }, // always the highest
		culture: func(context.Context, uuid.UUID) (int64, error) { return 500, nil }}
	movement := troops_en_route.Movement{
		MovementID: uuid.New(), FromVillageID: uuid.New(), ToVillageID: uuid.New(), MovementType: support.MovementAttack,
		Troops: support.Troops{support.Legionnaire: 10, support.Senator: 2}, AttackerTribe: support.Roman, Phase: troops_en_route.ToTarget,
		CatapultTarget: support.Warehouse, TwoCatapultRows: true, AttackerVillages: 2, DefenderVillages: 3, CurrentTick: 77,
	}
	if err := p.execute(t.Context(), infra.Todo[troops_en_route.Movement]{Item: movement}); err != nil {
		t.Fatal(err)
	}
	cmd, ok := bus.commands[0].(troop_arrival.ResolveBattleCommand)
	if !ok {
		t.Fatalf("dispatched %T", bus.commands[0])
	}
	if len(cmd.CatapultRolls) != 2 || len(cmd.LoyaltyRolls) != 2 || cmd.LoyaltyRolls[0] != 30 || cmd.LoyaltyRolls[1] != 30 {
		t.Errorf("rolls: catapults %v loyalty %v", cmd.CatapultRolls, cmd.LoyaltyRolls)
	}
	if cmd.CatapultTarget != support.Warehouse || !cmd.TwoCatapultRows || cmd.AttackerCulturePoints != 500 || cmd.AttackerVillages != 2 || cmd.DefenderVillages != 3 || cmd.CurrentTick != 77 {
		t.Errorf("command = %+v", cmd)
	}
	// Teuton chiefs roll 20-25.
	movement.AttackerTribe = support.Teutons
	movement.Troops = support.Troops{support.Chief: 1}
	if rolls := p.loyaltyRolls(movement); len(rolls) != 1 || rolls[0] != 25 {
		t.Errorf("Teuton rolls = %v", rolls)
	}
}

func TestTheProcessorSendsEachPhase(t *testing.T) {
	tests := []struct {
		name string
		m    troops_en_route.Movement
		want cqrs.Command
	}{
		{"scouts", troops_en_route.Movement{MovementType: support.MovementSpy, Phase: troops_en_route.ToTarget, ScoutOption: support.ScoutDefences}, troop_arrival.ScoutCommand{}},
		{"reinforcement", troops_en_route.Movement{MovementType: support.MovementReinforce, Phase: troops_en_route.ToTarget}, troop_arrival.ReinforceCommand{}},
		{"returning", troops_en_route.Movement{MovementType: support.MovementAttack, Phase: troops_en_route.Returning}, send_troops.ReturnCommand{}},
		{"conquered", troops_en_route.Movement{MovementType: support.MovementAttack, Phase: troops_en_route.Conquered}, send_troops.RecordConquestCommand{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bus := &recorder{}
			p := &processor{bus: bus, roll: func(int) int { return 0 }}
			if err := p.execute(t.Context(), infra.Todo[troops_en_route.Movement]{Item: tt.m}); err != nil {
				t.Fatal(err)
			}
			if got := bus.commands[0].CommandType(); got != tt.want.CommandType() {
				t.Errorf("dispatched %s, want %s", got, tt.want.CommandType())
			}
			if scout, ok := bus.commands[0].(troop_arrival.ScoutCommand); ok && scout.Option != support.ScoutDefences {
				t.Errorf("scout option lost: %+v", scout)
			}
		})
	}
}

func TestARaidOnAnOasisSpawnsItAndFights(t *testing.T) {
	bus := &recorder{}
	wid := uuid.New()
	oasis := support.OasisID(wid, 4242)
	p := &processor{bus: bus, roll: func(int) int { return 0 }, tile: func(_ context.Context, w uuid.UUID, x, y int) (*world_map.TileReadModel, error) {
		if w != wid || x != 7 || y != -3 {
			t.Errorf("looked up %s %d|%d", w, x, y)
		}
		return &world_map.TileReadModel{Coordinate: world.NewCoordinate(7, -3), Tile: world.NewOasis(4), IsOasis: true, OasisID: oasis, TileID: 4242, Seed: 99, Speed: 10}, nil
	}}
	m := troops_en_route.Movement{WorldID: wid, MovementID: uuid.New(), FromVillageID: uuid.New(), FromPlayerID: uuid.New(), ToVillageID: oasis, TargetIsOasis: true, ToX: 7, ToY: -3,
		MovementType: support.MovementRaid, Troops: support.Troops{support.Legionnaire: 10}, AttackerTribe: support.Roman, AttackerPop: 80, Phase: troops_en_route.ToTarget, CurrentTick: 300}
	if err := p.execute(t.Context(), infra.Todo[troops_en_route.Movement]{Item: m}); err != nil {
		t.Fatal(err)
	}
	if len(bus.commands) != 2 {
		t.Fatalf("dispatched %d commands", len(bus.commands))
	}
	spawn, ok := bus.commands[0].(spawn_oasis.Command)
	if !ok || spawn.OasisID != oasis || spawn.Layout != 4 || spawn.TileID != 4242 || spawn.Speed != 10 || spawn.CurrentTick != 300 || spawn.X != 7 || spawn.Y != -3 {
		t.Errorf("spawn = %+v", bus.commands[0])
	}
	if want := support.InitialOasisAnimals(4, 99, 4242); spawn.Animals[support.Rat] != want[support.Rat] || spawn.Animals[support.Rat] < 10 {
		t.Errorf("animals = %v, want %v", spawn.Animals, want)
	}
	raid, ok := bus.commands[1].(resolve_oasis_raid.Command)
	if !ok || raid.OasisID != oasis || raid.MovementID != m.MovementID || raid.AttackerVillage != m.FromVillageID || raid.AttackerPlayer != m.FromPlayerID || raid.AttackerPop != 80 || raid.CurrentTick != 300 || raid.Attacker.Troops[support.Legionnaire] != 10 {
		t.Errorf("raid = %+v", bus.commands[1])
	}
	// A village at the coordinates is a mistake, not a fight.
	p.tile = func(context.Context, uuid.UUID, int, int) (*world_map.TileReadModel, error) {
		return &world_map.TileReadModel{IsVillage: true}, nil
	}
	if err := p.execute(t.Context(), infra.Todo[troops_en_route.Movement]{Item: m}); err == nil {
		t.Errorf("fought a village as an oasis")
	}
}
