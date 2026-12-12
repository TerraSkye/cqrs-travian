package buildings_under_construction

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
const ProjectionName = "buildings_under_construction"

// Building is a building under construction.
type Building struct {
	QueueID      uuid.UUID
	WorldID      uuid.UUID
	VillageID    uuid.UUID
	Slot         int
	BuildingType support.BuildingType
	NewLevel     int
	EndTick      int64 // tick at which construction finishes
	CurrentTick  int64 // the world's tick when the item was claimed
}

// queueTrack identifies one of a village's two building queues, each holding
// at most one job: slots 1-18 are resource fields, slots 19-40 are buildings.
type queueTrack struct {
	villageID uuid.UUID
	fields    bool
}

func trackOf(villageID uuid.UUID, slot int) queueTrack {
	return queueTrack{villageID: villageID, fields: slot <= 18}
}

// TodoList lists the buildings under construction, until they are recorded as
// completed or cancelled.
type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[queueTrack, Building]
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[queueTrack, Building]()}
}

// NewProjection keeps list up to date.
func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onBuildingQueued),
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
	return nil
}

// Claim leases the buildings whose construction has finished, each with
// the tick it was claimed at.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Building], error) {
	claimed, err := l.todo.Claim(ctx, req, func(b Building) bool {
		return b.EndTick <= l.ticks.Get(b.WorldID)
	})
	for i := range claimed {
		claimed[i].Item.CurrentTick = l.ticks.Get(claimed[i].Item.WorldID)
	}
	return claimed, err
}

func (l *TodoList) onBuildingQueued(ctx context.Context, event *events.BuildingQueued) error {
	l.todo.Put(ctx, trackOf(event.VillageID, event.Slot), Building{
		QueueID:      event.QueueID,
		WorldID:      event.WorldID,
		VillageID:    event.VillageID,
		Slot:         event.Slot,
		BuildingType: event.BuildingType,
		NewLevel:     event.ToLevel,
		EndTick:      l.ticks.Get(event.WorldID) + event.DurationTicks,
	})
	return nil
}

func (l *TodoList) onBuildingCompleted(_ context.Context, event *events.BuildingCompleted) error {
	l.todo.DeleteIf(trackOf(event.VillageID, event.Slot), func(b Building) bool {
		return b.QueueID == event.QueueID
	})
	return nil
}

func (l *TodoList) onBuildingCancelled(_ context.Context, event *events.BuildingCancelled) error {
	l.todo.DeleteIf(trackOf(event.VillageID, event.Slot), func(b Building) bool {
		return b.QueueID == event.QueueID
	})
	return nil
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.ticks.Delete(event.WorldID)
	l.todo.DeleteWhere(func(item Building) bool { return item.WorldID == event.WorldID })
	return nil
}
