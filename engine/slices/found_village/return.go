package found_village

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var ErrPartyNotFound = errors.New("no settler party on its way under that movement")

var _ cqrs.Command = (*TurnBackCommand)(nil)

// TurnBackCommand turns a party of settlers back home because the tile
// they arrived at is taken; they get back after the same travel time
// (Automation::sendSettlersComplete). The village_founding processor
// sends it with the world's tick.
type TurnBackCommand struct {
	WorldID     uuid.UUID
	VillageID   uuid.UUID
	MovementID  uuid.UUID
	CurrentTick int64
}

func (c TurnBackCommand) CommandType() string { return "found_village.TurnBackCommand" }

func (c TurnBackCommand) AggregateID() string { return c.VillageID.String() }

func decideTurnBack(s state, cmd TurnBackCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.returned[cmd.MovementID] {
		return nil, nil
	}
	party, ok := s.parties[cmd.MovementID]
	if !ok {
		return nil, ErrPartyNotFound
	}
	if party.turnedBack {
		return nil, nil
	}
	return []cqrs.Event{
		&events.SettlersTurnedBack{
			WorldID:        cmd.WorldID,
			MovementID:     cmd.MovementID,
			VillageID:      cmd.VillageID,
			NewVillageID:   party.newVillageID,
			Troops:         party.troops,
			TurnedBackTick: cmd.CurrentTick,
			ArrivalTick:    cmd.CurrentTick + party.travel,
		},
	}, nil
}

func NewTurnBackCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd TurnBackCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideTurnBack, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*ReturnCommand)(nil)

// ReturnCommand puts a party of settlers that turned back home again
// (TroopsReturned, at CurrentTick); the expansion slot they took is free
// again.
type ReturnCommand struct {
	WorldID     uuid.UUID
	VillageID   uuid.UUID
	MovementID  uuid.UUID
	CurrentTick int64
}

func (c ReturnCommand) CommandType() string { return "found_village.ReturnCommand" }

func (c ReturnCommand) AggregateID() string { return c.VillageID.String() }

func decideReturn(s state, cmd ReturnCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.returned[cmd.MovementID] {
		return nil, nil
	}
	party, ok := s.parties[cmd.MovementID]
	if !ok || !party.turnedBack {
		return nil, ErrPartyNotFound
	}
	return []cqrs.Event{
		&events.TroopsReturned{WorldID: cmd.WorldID, MovementID: cmd.MovementID, VillageID: cmd.VillageID, Troops: party.troops, Resources: support.Resources{}, Tick: cmd.CurrentTick},
	}, nil
}

func NewReturnCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd ReturnCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideReturn, cqrs.WithStreamState(cqrs.StreamExists{}))
}
