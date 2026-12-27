package buildings_under_construction

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/projection"
)

// ProjectionName names the projection that keeps this todo list up to date.
const ProjectionName = "buildings_under_construction"

// Building is a building under construction.
type Building struct {
	QueueID      uuid.UUID
	WorldID      uuid.UUID
	VillageID    uuid.UUID
	Slot         int
	BuildingType support.BuildingType
	NewLevel     int
	EndTick      int64     // tick at which construction finishes
	CurrentTick  int64     // the world's tick when the item was claimed
	WaitsFor     uuid.UUID // the job ahead in the waiting loop, until it is done
}

// TodoList lists the buildings under construction, until they are recorded as
// completed or cancelled.
type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[uuid.UUID, Building] // by job (QueueID)
	// open holds the jobs on the list, so a waiting job is not claimed
	// before the job ahead is done (they would complete out of order).
	open sync.Map
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[uuid.UUID, Building]()}
}

// NewProjection keeps list up to date.
func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onBuildingQueued),
		cqrs.OnEvent(list.onBuildingRescheduled),
		cqrs.OnEvent(list.onBuildingCompleted),
		cqrs.OnEvent(list.onBuildingCancelled),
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
	l.open.Clear()
	return nil
}

// Claim leases the buildings whose construction has finished, each with
// the tick it was claimed at.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Building], error) {
	claimed, err := l.todo.Claim(ctx, req, func(b Building) bool {
		if _, ahead := l.open.Load(b.WaitsFor); ahead {
			return false
		}
		return b.EndTick <= l.ticks.Get(b.WorldID)
	})
	for i := range claimed {
		claimed[i].Item.CurrentTick = l.ticks.Get(claimed[i].Item.WorldID)
	}
	return claimed, err
}

func (l *TodoList) onBuildingQueued(ctx context.Context, event *events.BuildingQueued) error {
	// A job is done DurationTicks after it starts: when queued, or for
	// one in the waiting loop when the job ahead is done.
	start := event.StartTick
	if start == 0 {
		start = l.ticks.Get(event.WorldID)
	}
	l.open.Store(event.QueueID, true)
	l.todo.Put(ctx, event.QueueID, Building{
		QueueID:      event.QueueID,
		WorldID:      event.WorldID,
		VillageID:    event.VillageID,
		Slot:         event.Slot,
		BuildingType: event.BuildingType,
		NewLevel:     event.ToLevel,
		EndTick:      start + event.DurationTicks,
		WaitsFor:     event.WaitsFor,
	})
	return nil
}

// onBuildingRescheduled moves a waiting job up when the job ahead was
// cancelled.
func (l *TodoList) onBuildingRescheduled(ctx context.Context, event *events.BuildingRescheduled) error {
	l.todo.Update(ctx, event.QueueID, func(b *Building) {
		b.NewLevel = event.ToLevel
		b.EndTick = event.StartTick + event.DurationTicks
		b.WaitsFor = uuid.Nil
	})
	return nil
}

func (l *TodoList) onBuildingCompleted(_ context.Context, event *events.BuildingCompleted) error {
	l.open.Delete(event.QueueID)
	l.todo.Delete(event.QueueID)
	return nil
}

func (l *TodoList) onBuildingCancelled(_ context.Context, event *events.BuildingCancelled) error {
	l.open.Delete(event.QueueID)
	l.todo.Delete(event.QueueID)
	return nil
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.ticks.Delete(event.WorldID)
	l.todo.DeleteWhere(func(item Building) bool {
		if item.WorldID == event.WorldID {
			l.open.Delete(item.QueueID)
			return true
		}
		return false
	})
	return nil
}
