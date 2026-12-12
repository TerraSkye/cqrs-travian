package troops_in_training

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
const ProjectionName = "troops_in_training"

// Batch is a batch of troops in training.
type Batch struct {
	QueueID      uuid.UUID
	WorldID      uuid.UUID
	VillageID    uuid.UUID
	TroopType    support.TroopType
	BuildingSlot int
	Remaining    int   // units still to finish
	TicksPerUnit int64 // training time of one unit
	NextTick     int64 // when the next unit is done
	CurrentTick  int64 // the world's tick when the item was claimed
}

// EndTick is when the last unit is done.
func (b Batch) EndTick() int64 { return b.NextTick + int64(b.Remaining-1)*b.TicksPerUnit }

// Due is how many units are done at tick that were not recorded yet.
func (b Batch) Due(tick int64) int {
	if tick < b.NextTick || b.TicksPerUnit <= 0 {
		if tick >= b.NextTick {
			return b.Remaining
		}
		return 0
	}
	return min(b.Remaining, 1+int((tick-b.NextTick)/b.TicksPerUnit))
}

// TodoList lists the training batches in flight across all villages, keyed
// by QueueID, until their last unit is recorded. A building trains its
// batches one after the other, one unit at a time, as the original did:
// a batch starts when the building's previous batch ends.
type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[uuid.UUID, Batch]
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[uuid.UUID, Batch]()}
}

// NewProjection keeps list up to date.
func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onTroopTrainingQueued),
		cqrs.OnEvent(list.onTroopTrainingCompleted),
		cqrs.OnEvent(list.onVillageConquered),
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

// Claim leases the batches with a unit done, each with the tick it was
// claimed at, so the processor knows how many units are due.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Batch], error) {
	claimed, err := l.todo.Claim(ctx, req, func(b Batch) bool {
		return b.NextTick <= l.ticks.Get(b.WorldID)
	})
	for i := range claimed {
		claimed[i].Item.CurrentTick = l.ticks.Get(claimed[i].Item.WorldID)
	}
	return claimed, err
}

func (l *TodoList) onTroopTrainingQueued(ctx context.Context, event *events.TroopTrainingQueued) error {
	now := l.ticks.Get(event.WorldID)
	// The building trains batches in turn: this one starts when its
	// previous batch ends.
	start := now
	for _, other := range l.todo.Items() {
		if other.VillageID == event.VillageID && other.BuildingSlot == event.BuildingSlot && other.EndTick() > start {
			start = other.EndTick()
		}
	}
	l.todo.Put(ctx, event.QueueID, Batch{
		QueueID:      event.QueueID,
		WorldID:      event.WorldID,
		VillageID:    event.VillageID,
		TroopType:    event.TroopType,
		BuildingSlot: event.BuildingSlot,
		Remaining:    event.Amount,
		TicksPerUnit: event.DurationTicks,
		NextTick:     start + event.DurationTicks,
	})
	return nil
}

func (l *TodoList) onTroopTrainingCompleted(ctx context.Context, event *events.TroopTrainingCompleted) error {
	l.todo.Update(ctx, event.QueueID, func(b *Batch) {
		b.Remaining -= event.Amount
		b.NextTick += int64(event.Amount) * b.TicksPerUnit
	})
	l.todo.DeleteIf(event.QueueID, func(b Batch) bool { return b.Remaining <= 0 })
	return nil
}

// onVillageConquered drops the batches of a conquered village: conquest
// cancels the training queue (EVENTMODELING_CORRECTIONS.md #4).
func (l *TodoList) onVillageConquered(_ context.Context, event *events.VillageConquered) error {
	l.todo.DeleteWhere(func(b Batch) bool { return b.VillageID == event.VillageID })
	return nil
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.ticks.Delete(event.WorldID)
	l.todo.DeleteWhere(func(item Batch) bool { return item.WorldID == event.WorldID })
	return nil
}
