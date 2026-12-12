package demolitions_in_progress

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/projection"
)

// ProjectionName names the projection that keeps this todo list up to date.
const ProjectionName = "demolitions_in_progress"

const secondsPerTick = support.SecondsPerTick

// Demolition is a demolition in progress.
type Demolition struct {
	DemolitionID uuid.UUID
	WorldID      uuid.UUID
	VillageID    uuid.UUID
	Slot         int
	BuildingType support.BuildingType
	NewLevel     int
	EndTick      int64
	CurrentTick  int64 // the world's tick when the item was claimed
}

// TodoList lists the demolitions in progress, at most one per village, until
// they are recorded as done.
type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[uuid.UUID, Demolition]
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[uuid.UUID, Demolition]()}
}

// NewProjection keeps list up to date.
func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onBuildingDemolitionQueued),
		cqrs.OnEvent(list.onBuildingDemolished),
		cqrs.OnEvent(list.onBuildingDemolitionCancelled),
		cqrs.OnEvent(list.onTick),
		cqrs.OnEvent(list.onWorldEnded),
	)
	return projection.Definition{
		Name:       ProjectionName,
		Handler:    processor,
		EventTypes: processor.StreamFilter(),
		Reset:      list.Reset,
	}
}

// Reset empties the list so the projection can be rebuilt from the log.
func (l *TodoList) Reset(context.Context) error {
	l.ticks.Reset()
	l.todo.Reset()
	return nil
}

// Claim leases the demolitions whose timer has expired, each with the
// tick it was claimed at.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Demolition], error) {
	claimed, err := l.todo.Claim(ctx, req, func(d Demolition) bool {
		return d.EndTick <= l.ticks.Get(d.WorldID)
	})
	for i := range claimed {
		claimed[i].Item.CurrentTick = l.ticks.Get(claimed[i].Item.WorldID)
	}
	return claimed, err
}

func (l *TodoList) onBuildingDemolitionQueued(ctx context.Context, event *events.BuildingDemolitionQueued) error {
	l.todo.Put(ctx, event.VillageID, Demolition{
		DemolitionID: event.DemolitionID,
		WorldID:      event.WorldID,
		VillageID:    event.VillageID,
		Slot:         event.Slot,
		BuildingType: event.BuildingType,
		NewLevel:     event.ToLevel,
		EndTick:      l.ticks.Get(event.WorldID) + ceilDiv(event.DurationTicks, secondsPerTick),
	})
	return nil
}

func (l *TodoList) onBuildingDemolished(_ context.Context, event *events.BuildingDemolished) error {
	l.todo.DeleteIf(event.VillageID, func(d Demolition) bool {
		return d.DemolitionID == event.DemolitionID
	})
	return nil
}

func (l *TodoList) onBuildingDemolitionCancelled(_ context.Context, event *events.BuildingDemolitionCancelled) error {
	l.todo.DeleteIf(event.VillageID, func(d Demolition) bool {
		return d.DemolitionID == event.DemolitionID
	})
	return nil
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.ticks.Delete(event.WorldID)
	l.todo.DeleteWhere(func(item Demolition) bool { return item.WorldID == event.WorldID })
	return nil
}

// ceilDiv returns ceil(a/b). Returns 0 for a <= 0 (instantaneous demolitions).
func ceilDiv(a, b int64) int64 {
	if a <= 0 {
		return 0
	}
	return (a + b - 1) / b
}
