package found_village

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Command = (*SettleCommand)(nil)

// SettleCommand starts the stream of the village the settlers arrived at,
// with VillageCreated and the Main Building every village has. The
// village_founding processor sends it, after AnnounceCommand, once the
// party has arrived and the tile is still a free village tile, with the
// tile's layout and the world's tick, from which the village produces.
type SettleCommand struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	PlayerID        uuid.UUID
	SourceVillageID uuid.UUID
	Name            string
	Coordinate      world.Coordinate
	Tribe           support.Tribe
	Speed           int
	Layout          [18]support.BuildingType
	CurrentTick     int64
}

func (c SettleCommand) CommandType() string { return "found_village.SettleCommand" }

func (c SettleCommand) AggregateID() string { return c.VillageID.String() }

type settleState struct{ exists bool }

func settleInitial() settleState { return settleState{} }

func settleEvolve(s settleState, envelope *cqrs.Envelope) settleState {
	if _, ok := envelope.Event.(*events.VillageCreated); ok {
		s.exists = true
	}
	return s
}

func settleDecide(s settleState, cmd SettleCommand) ([]cqrs.Event, error) {
	// Idempotent: the processor may send the command again.
	if s.exists {
		return nil, nil
	}
	return []cqrs.Event{
		&events.VillageCreated{
			WorldID:             cmd.WorldID,
			PlayerID:            cmd.PlayerID,
			VillageID:           cmd.VillageID,
			Name:                cmd.Name,
			Coordinate:          cmd.Coordinate,
			Tribe:               cmd.Tribe,
			IsCapital:           false,
			ResourceFieldLayout: cmd.Layout,
			SpeedMultiplier:     max(cmd.Speed, 1),
			Tick:                cmd.CurrentTick,
		},
		// As create_village: every village starts with a Main Building.
		&events.BuildingCompleted{
			WorldID:      cmd.WorldID,
			VillageID:    cmd.VillageID,
			QueueID:      uuid.NewSHA1(cmd.VillageID, []byte("main building")),
			BuildingType: support.MainBuilding,
			Slot:         support.MainBuildingSlot,
			NewLevel:     1,
			Tick:         cmd.CurrentTick,
		},
	}, nil
}

func NewSettleCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd SettleCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, settleInitial, settleEvolve, settleDecide)
}

var _ cqrs.Command = (*AnnounceCommand)(nil)

// AnnounceCommand records on the world's stream that settlers founded a
// village: VillageFounded, which join_world and session read there. The
// village_founding processor sends it before SettleCommand.
type AnnounceCommand struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	PlayerID        uuid.UUID
	SourceVillageID uuid.UUID
	Name            string
	Coordinate      world.Coordinate
}

func (c AnnounceCommand) CommandType() string { return "found_village.AnnounceCommand" }

func (c AnnounceCommand) AggregateID() string { return c.WorldID.String() }

type announceState struct {
	founded map[uuid.UUID]bool
}

func announceInitial() announceState { return announceState{founded: make(map[uuid.UUID]bool)} }

func announceEvolve(s announceState, envelope *cqrs.Envelope) announceState {
	switch event := envelope.Event.(type) {
	case *events.VillageFounded:
		s.founded[event.VillageID] = true
	case *events.PlayerJoinedWorld:
		s.founded[event.VillageID] = true
	}
	return s
}

func announceDecide(s announceState, cmd AnnounceCommand) ([]cqrs.Event, error) {
	// Idempotent: the processor may send the command again.
	if s.founded[cmd.VillageID] {
		return nil, nil
	}
	return []cqrs.Event{
		&events.VillageFounded{
			WorldID:       cmd.WorldID,
			PlayerID:      cmd.PlayerID,
			VillageID:     cmd.VillageID,
			SourceVillage: cmd.SourceVillageID,
			Name:          cmd.Name,
			Coordinate:    cmd.Coordinate,
			SettlersUsed:  support.SettlersPerVillage,
		},
	}, nil
}

func NewAnnounceCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd AnnounceCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, announceInitial, announceEvolve, announceDecide, cqrs.WithStreamState(cqrs.StreamExists{}))
}
