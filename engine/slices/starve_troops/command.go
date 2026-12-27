/*
Package starve_troops lets troops die that a village cannot feed
(Automation::starvation).

# Aggregate

The village's stream: its balance sheet (economy.Village, whose Owed is
the crop eaten beyond an empty granary) and the reinforcements stationed
in it, in the order they arrived.

# Business Rules

 1. Only a village that is Starving at CurrentTick loses troops: the
    granary is empty, it grows less crop than it eats, and it has crop
    owed (economy.Village.Starving). The Plus crop bonus counts, as
    ProductionBonus side-loaded by the starvation processor.
 2. Reinforcements die first, the party that came first first, then the
    village's own troops (starvation's first not-empty troop array:
    enforcements before units).
 3. Within a party the most numerous unit dies, one at a time (the
    lowest unit on a tie), each paying its upkeep, until the crop owed is
    paid. What a last unit pays beyond it is not credited (the legacy
    set the crop to that unit's upkeep: at most a few crop).
 4. A village whose troops are all gone and still owes crop owes no more:
    the population does not starve (starvation skipped a village without
    troops and reset starv).
*/
package starve_troops

import (
	"context"
	"errors"
	"maps"
	"slices"

	"cqrs-travian/engine/economy"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var ErrVillageNotFound = errors.New("village not found")

var _ cqrs.Command = (*Command)(nil)

// Command lets the troops of VillageID starve that it cannot feed at
// CurrentTick.
type Command struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	ProductionBonus [4]int
	CurrentTick     int64
}

func (c Command) CommandType() string { return "starve_troops.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	village economy.Village
	order   []uuid.UUID                  // stationed parties, first come first
	parties map[uuid.UUID]support.Troops // by movement
}

func initialState() state { return state{parties: make(map[uuid.UUID]support.Troops)} }

func evolve(s state, envelope *cqrs.Envelope) state {
	s.village.Apply(envelope)
	switch event := envelope.Event.(type) {
	case *events.ReinforcementArrived:
		if _, ok := s.parties[event.MovementID]; !ok {
			s.order = append(s.order, event.MovementID)
		}
		s.parties[event.MovementID] = maps.Clone(event.Troops)
	case *events.BattleResolved:
		for movement, losses := range event.ReinforcementLosses {
			s.take(movement, losses)
		}
	case *events.ReinforcementRecalled:
		s.take(event.MovementID, event.Troops)
	case *events.TroopsStarved:
		for movement, dead := range event.Reinforcements {
			s.take(movement, dead)
		}
	}
	return s
}

// take takes troops off a party, forgetting it when nobody is left.
func (s *state) take(movement uuid.UUID, troops support.Troops) {
	party, ok := s.parties[movement]
	if !ok {
		return
	}
	left := int64(0)
	for tt, n := range troops {
		party[tt] -= n
	}
	for _, n := range party {
		left += max(n, 0)
	}
	if left <= 0 {
		delete(s.parties, movement)
		s.order = slices.DeleteFunc(s.order, func(id uuid.UUID) bool { return id == movement })
	}
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.village.Exists {
		return nil, ErrVillageNotFound
	}
	v := s.village
	v.Bonus = cmd.ProductionBonus
	if !v.Starving(cmd.CurrentTick) {
		return nil, nil
	}
	v.Settle(cmd.CurrentTick)
	owed := v.Owed
	evt := &events.TroopsStarved{WorldID: cmd.WorldID, VillageID: cmd.VillageID, Reinforcements: make(map[uuid.UUID]support.Troops), Tick: cmd.CurrentTick}
	for _, movement := range s.order {
		if owed <= 0 {
			break
		}
		var dead support.Troops
		dead, owed = starve(s.parties[movement], owed)
		if len(dead) > 0 {
			evt.Reinforcements[movement] = dead
		}
	}
	if owed > 0 {
		evt.Own, _ = starve(v.Troops, owed)
	}
	return []cqrs.Event{evt}, nil
}

// starve kills units of troops, the most numerous first, one at a time,
// until their upkeep pays owed; it returns the dead and what is still
// owed.
func starve(troops support.Troops, owed int64) (support.Troops, int64) {
	left := maps.Clone(troops)
	dead := make(support.Troops)
	types := slices.Sorted(maps.Keys(left))
	for owed > 0 {
		most := support.TroopType(0)
		for _, tt := range types {
			if left[tt] > 0 && (most == 0 || left[tt] > left[most]) {
				most = tt
			}
		}
		if most == 0 {
			break
		}
		left[most]--
		dead[most]++
		owed -= max(support.TroopUpkeep(support.Troops{most: 1}), 1)
	}
	if len(dead) == 0 {
		return nil, owed
	}
	return dead, owed
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}
