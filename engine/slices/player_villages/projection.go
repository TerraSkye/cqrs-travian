package player_villages

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/world"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "player_villages"

// Village is one of a player's villages.
type Village struct {
	VillageID  uuid.UUID
	Name       string
	Coordinate world.Coordinate
	IsCapital  bool
}

var (
	mu       sync.RWMutex
	villages = make(map[uuid.UUID][]Village) // player → villages, in creation order
	worlds   = make(map[uuid.UUID]uuid.UUID) // player → world, to forget ended worlds
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onVillageCreated),
		cqrs.OnEvent(p.onVillageRenamed),
		cqrs.OnEvent(p.onVillageConquered),
		cqrs.OnEvent(p.onWorldEnded),
	)
}

func NewProjection() projection.Definition {
	processor := NewProjector()
	return projection.Definition{
		Name:       ProjectionName,
		Handler:    processor,
		EventTypes: processor.StreamFilter(),
		Reset:      Reset,
	}
}

func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	villages = make(map[uuid.UUID][]Village)
	worlds = make(map[uuid.UUID]uuid.UUID)
	return nil
}

func (p *projector) onVillageCreated(_ context.Context, event *events.VillageCreated) error {
	mu.Lock()
	defer mu.Unlock()
	for _, v := range villages[event.PlayerID] {
		if v.VillageID == event.VillageID {
			return nil
		}
	}
	villages[event.PlayerID] = append(villages[event.PlayerID], Village{
		VillageID:  event.VillageID,
		Name:       event.Name,
		Coordinate: event.Coordinate,
		IsCapital:  event.IsCapital,
	})
	worlds[event.PlayerID] = event.WorldID
	return nil
}

// onVillageConquered moves a village to its new owner's list.
func (p *projector) onVillageConquered(_ context.Context, event *events.VillageConquered) error {
	mu.Lock()
	defer mu.Unlock()
	var moved *Village
	kept := villages[event.PreviousOwnerID][:0]
	for _, v := range villages[event.PreviousOwnerID] {
		if v.VillageID == event.VillageID {
			taken := v
			moved = &taken
			continue
		}
		kept = append(kept, v)
	}
	villages[event.PreviousOwnerID] = kept
	if moved == nil {
		return nil
	}
	moved.IsCapital = false
	villages[event.NewOwnerID] = append(villages[event.NewOwnerID], *moved)
	worlds[event.NewOwnerID] = event.WorldID
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	for player, w := range worlds {
		if w == event.WorldID {
			delete(villages, player)
			delete(worlds, player)
		}
	}
	return nil
}

func (p *projector) onVillageRenamed(_ context.Context, event *events.VillageRenamed) error {
	mu.Lock()
	defer mu.Unlock()
	for _, list := range villages {
		for i := range list {
			if list[i].VillageID == event.VillageID {
				list[i].Name = event.NewName
			}
		}
	}
	return nil
}
