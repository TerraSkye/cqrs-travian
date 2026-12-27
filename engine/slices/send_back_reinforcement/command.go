/*
Package send_back_reinforcement sends stationed reinforcements home: "Send
back" on the Rally Point, by the village that hosts them (a2b.php?w=) or
by the player who sent them (a2b.php?r=), Units::sendTroopsBack.

# Aggregate

The host village's stream, where the party was stationed
(ReinforcementArrived) and where its battle losses are recorded
(BattleResolved.ReinforcementLosses).

# Business Rules

 1. Only the host village's owner or the party's sender sends it back
    ("You cant change someones troops.").
 2. No more of a unit than the party still has, and no negative counts
    ("You can't send back more units than you have", "... negative
    units."); at least one unit (the legacy started an empty walk).
 3. What is not sent back stays stationed; the rest walks home at the
    speed of its slowest unit, with the home village's Tournament Square
    (getWalkingTroopsTime mode 1 from the party's village, side-loaded as
    HomeTournamentSquare) over Distance (side-loaded by the page).
 4. From then on the host no longer feeds them (economy.Village Guests);
    the troop_movement processor brings them home at ReturnTick.
*/
package send_back_reinforcement

import (
	"context"
	"errors"
	"maps"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/send_troops"
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrVillageNotFound = errors.New("village not found")
	ErrPartyNotFound   = errors.New("no such reinforcement in the village")
	ErrNotYours        = errors.New("You cant change someones troops.")
	ErrTooMany         = errors.New("You can't send back more units than you have")
	ErrNegative        = errors.New("You can't send back negative units.")
	ErrNoTroops        = errors.New("You need to select min. one troop")
	ErrInvalidDistance = errors.New("distance must be positive")
)

var _ cqrs.Command = (*Command)(nil)

// Command sends Troops of the party that came by MovementID back from
// VillageID (the host) on PlayerID's order.
type Command struct {
	WorldID              uuid.UUID
	VillageID            uuid.UUID // the host
	MovementID           uuid.UUID
	PlayerID             uuid.UUID
	Troops               support.Troops
	Distance             float64 // from the host to the party's village
	HomeTournamentSquare int
	CurrentTick          int64
}

func (c Command) CommandType() string { return "send_back_reinforcement.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type party struct {
	fromVillageID uuid.UUID
	fromPlayerID  uuid.UUID
	troops        support.Troops
}

type state struct {
	villageExists bool
	playerID      uuid.UUID
	speed         int
	parties       map[uuid.UUID]*party // by the movement they came by
}

func initialState() state { return state{parties: make(map[uuid.UUID]*party)} }

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.playerID = event.PlayerID
		s.speed = max(event.SpeedMultiplier, 1)
	case *events.VillageConquered:
		s.playerID = event.NewOwnerID
	case *events.ReinforcementArrived:
		s.parties[event.MovementID] = &party{fromVillageID: event.FromVillageID, fromPlayerID: event.FromPlayerID, troops: maps.Clone(event.Troops)}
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
	p, ok := s.parties[movement]
	if !ok {
		return
	}
	left := int64(0)
	for tt, n := range troops {
		p.troops[tt] -= n
	}
	for _, n := range p.troops {
		left += max(n, 0)
	}
	if left <= 0 {
		delete(s.parties, movement)
	}
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	p, ok := s.parties[cmd.MovementID]
	if !ok {
		return nil, ErrPartyNotFound
	}
	if cmd.PlayerID != s.playerID && cmd.PlayerID != p.fromPlayerID {
		return nil, ErrNotYours
	}
	sent := make(support.Troops)
	for tt, n := range cmd.Troops {
		switch {
		case n < 0:
			return nil, ErrNegative
		case n == 0:
			continue
		case n > p.troops[tt]:
			return nil, ErrTooMany
		}
		sent[tt] = n
	}
	if len(sent) == 0 {
		return nil, ErrNoTroops
	}
	if cmd.Distance <= 0 {
		return nil, ErrInvalidDistance
	}
	travel := support.TicksFor(send_troops.TravelSeconds(cmd.Distance, support.SlowestSpeed(sent), cmd.HomeTournamentSquare), s.speed)
	return []cqrs.Event{&events.ReinforcementRecalled{
		WorldID:          cmd.WorldID,
		MovementID:       cmd.MovementID,
		ReturnMovementID: uuid.New(),
		FromVillageID:    p.fromVillageID,
		ToVillageID:      cmd.VillageID,
		Troops:           sent,
		ReturnTick:       cmd.CurrentTick + travel,
		Tick:             cmd.CurrentTick,
	}}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}
