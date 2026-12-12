package create_village

import (
	"bytes"
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"fmt"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Command = (*Command)(nil)

// Command creates a village in its own stream: a player's capital, once
// join_world has reserved its tile.
type Command struct {
	WorldID     uuid.UUID
	PlayerID    uuid.UUID
	VillageID   uuid.UUID
	Name        string
	Coordinate  world.Coordinate
	Tribe       support.Tribe
	IsCapital   bool
	Speed       int   // the world's speed multiplier; 0 means 1x
	CurrentTick int64 // the world's tick: the village produces from here
}

func (c Command) CommandType() string { return "create_village.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	exists bool
}

func initialState() state { return state{} }

func evolve(s state, envelope *cqrs.Envelope) state {
	switch envelope.Event.(type) {
	case *events.VillageCreated:
		s.exists = true
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	// Idempotent: the processor may send the command again for a village it
	// already created.
	if s.exists {
		return nil, nil
	}

	evs := []cqrs.Event{
		&events.VillageCreated{
			WorldID:             cmd.WorldID,
			PlayerID:            cmd.PlayerID,
			VillageID:           cmd.VillageID,
			Name:                cmd.Name,
			Coordinate:          cmd.Coordinate,
			Tribe:               cmd.Tribe,
			IsCapital:           cmd.IsCapital,
			ResourceFieldLayout: support.ResourceFieldLayout(3), // default 4-4-4-6
			SpeedMultiplier:     max(cmd.Speed, 1),
			Tick:                cmd.CurrentTick,
		},
		// Every village starts with a level 1 Main Building on slot 26, as
		// addVillage gave it (f26t=15, f26=1).
		&events.BuildingCompleted{
			WorldID:      cmd.WorldID,
			VillageID:    cmd.VillageID,
			QueueID:      uuid.NewSHA1(cmd.VillageID, []byte("main building")),
			BuildingType: support.MainBuilding,
			Slot:         support.MainBuildingSlot,
			NewLevel:     1,
		},
	}

	// TODO remove this is for debug purposes

	var fields = map[support.BuildingType][]int{
		support.Woodcutter: {1, 3, 14, 17},
		support.ClayPit:    {5, 6, 16, 18},
		support.IronMine:   {4, 7, 10, 11},
		support.Cropland:   {2, 8, 9, 12, 13, 14, 15},
	}

	for buildingType, slots := range fields {
		for _, slot := range slots {
			evs = append(evs, &events.BuildingCompleted{
				WorldID:      cmd.WorldID,
				VillageID:    cmd.VillageID,
				QueueID:      uuid.NewSHA1(cmd.VillageID, bytes.NewBufferString(fmt.Sprintf("%s-%d", buildingType.Name(), slot)).Bytes()),
				BuildingType: buildingType,
				Slot:         slot,
				NewLevel:     10,
			})
		}
	}

	evs = append(evs, &events.BuildingCompleted{
		WorldID:      cmd.WorldID,
		VillageID:    cmd.VillageID,
		QueueID:      uuid.NewSHA1(cmd.VillageID, bytes.NewBufferString(fmt.Sprintf("%s-%d", support.Granary.Name(), 20)).Bytes()),
		BuildingType: support.Granary,
		Slot:         20,
		NewLevel:     10,
	})

	evs = append(evs, &events.BuildingCompleted{
		WorldID:      cmd.WorldID,
		VillageID:    cmd.VillageID,
		QueueID:      uuid.NewSHA1(cmd.VillageID, bytes.NewBufferString(fmt.Sprintf("%s-%d", support.Warehouse.Name(), 21)).Bytes()),
		BuildingType: support.Warehouse,
		Slot:         21,
		NewLevel:     10,
	})

	return evs, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(
		eventStore,
		initialState,
		evolve,
		decide,
	)
}
