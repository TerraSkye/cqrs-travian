package resolve_oasis_raid

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var ErrOasisNotSpawned = errors.New("the oasis has not been spawned")

var _ cqrs.Command = (*Command)(nil)

// Command fights the raid MovementID from AttackerVillage at the oasis
// OasisID at CurrentTick. The attacker's troops, weapon levels, tribe,
// Brewery and population are side-loaded by the troop_movement processor
// from troops_en_route, as for a village.
type Command struct {
	WorldID         uuid.UUID
	OasisID         uuid.UUID
	MovementID      uuid.UUID
	AttackerVillage uuid.UUID
	AttackerPlayer  uuid.UUID
	AttackerTribe   support.Tribe
	Attacker        support.Army
	AttackerPop     int
	BreweryLevel    int
	CurrentTick     int64
}

func (c Command) CommandType() string { return "resolve_oasis_raid.Command" }

func (c Command) AggregateID() string { return c.OasisID.String() }

type state struct {
	spawned     bool
	layout      uint64
	speed       int
	animals     support.Troops // at animalsTick
	animalsTick int64
	stock       support.Resources // at stockTick
	stockTick   int64
	arrived     map[uuid.UUID]bool
}

func initialState() state {
	return state{animals: make(support.Troops), arrived: make(map[uuid.UUID]bool)}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.OasisAnimalsSpawned:
		s.spawned = true
		s.layout = event.Layout
		s.speed = max(event.Speed, 1)
		s.animals = clone(event.Animals)
		s.animalsTick = event.Tick
		s.stock = support.Resources{support.OasisStartStock, support.OasisStartStock, support.OasisStartStock, support.OasisStartStock}
		s.stockTick = event.Tick
	case *events.OasisRaided:
		s.animals = clone(event.Animals)
		s.animalsTick = event.Tick
		s.stock = event.Stock
		s.stockTick = event.Tick
		s.arrived[event.MovementID] = true
	}
	return s
}

func clone(troops support.Troops) support.Troops {
	out := make(support.Troops, len(troops))
	for tt, n := range troops {
		if n > 0 {
			out[tt] = n
		}
	}
	return out
}

// AnimalsAt is what the oasis holds at tick: the checkpoint grown back.
func (s state) animalsAt(tick int64) support.Troops {
	return support.RegrownAnimals(s.animals, s.layout, support.RegrowthIntervals(tick-s.animalsTick))
}

func (s state) stockAt(tick int64) support.Resources {
	return support.OasisStock(s.stock, tick-s.stockTick, s.speed)
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.spawned {
		return nil, ErrOasisNotSpawned
	}
	if s.arrived[cmd.MovementID] {
		return nil, nil
	}
	animals := s.animalsAt(cmd.CurrentTick)
	stock := s.stockAt(cmd.CurrentTick)
	out := support.Battle(support.BattleInput{
		Attacker:      cmd.Attacker,
		AttackerTribe: cmd.AttackerTribe,
		AttackerPop:   cmd.AttackerPop,
		BreweryLevel:  cmd.BreweryLevel,
		Defenders:     []support.Army{{Troops: animals}},
		Raid:          true,
	})
	loot := support.Loot(out.Bounty, stock, 0)
	killed := make(support.Troops)
	if len(out.DefenderLosses) > 0 {
		killed = out.DefenderLosses[0]
	}
	after := make(support.Troops)
	for tt, n := range animals {
		if left := n - killed[tt]; left > 0 {
			after[tt] = left
		}
	}
	var stockAfter support.Resources
	for i := range stock {
		stockAfter[i] = max(stock[i]-loot[i], 0)
	}
	battleID := uuid.New()
	battle := &events.BattleResolved{
		WorldID:              cmd.WorldID,
		BattleID:             battleID,
		AttackID:             cmd.MovementID,
		MovementID:           cmd.MovementID,
		AttackerVillage:      cmd.AttackerVillage,
		AttackerPlayer:       cmd.AttackerPlayer,
		DefenderVillage:      cmd.OasisID,
		AttackerTroopsBefore: cmd.Attacker.Troops,
		AttackerTroopsAfter:  out.Survivors,
		DefenderTroopsBefore: animals,
		DefenderTroopsAfter:  after,
		AttackerWon:          out.AttackerWon,
		ResourcesLooted:      loot,
		Raid:                 true,
		ResolvedTick:         cmd.CurrentTick,
	}
	raided := &events.OasisRaided{
		WorldID:         cmd.WorldID,
		OasisID:         cmd.OasisID,
		BattleID:        battleID,
		MovementID:      cmd.MovementID,
		AttackerVillage: cmd.AttackerVillage,
		AttackerPlayer:  cmd.AttackerPlayer,
		AnimalsKilled:   killed,
		ResourcesLooted: loot,
		Animals:         after,
		Stock:           stockAfter,
		Tick:            cmd.CurrentTick,
	}
	return []cqrs.Event{battle, raided}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}
