package research_in_progress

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
const ProjectionName = "research_in_progress"

// Research is a research in progress.
type Research struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	TroopType support.TroopType
	EndTick   int64
}

// TodoList lists the research in progress, at most one per village, mirroring
// the Academy's single-research-at-a-time rule, until it is recorded as
// completed.
type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[uuid.UUID, Research]
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[uuid.UUID, Research]()}
}

// NewProjection keeps list up to date.
func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onResearchStarted),
		cqrs.OnEvent(list.onResearchCompleted),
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

// Claim leases the research whose EndTick is reached.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Research], error) {
	return l.todo.Claim(ctx, req, func(r Research) bool {
		return r.EndTick <= l.ticks.Get(r.WorldID)
	})
}

func (l *TodoList) onResearchStarted(ctx context.Context, event *events.ResearchStarted) error {
	l.todo.Put(ctx, event.VillageID, Research{
		WorldID:   event.WorldID,
		VillageID: event.VillageID,
		TroopType: event.TroopType,
		EndTick:   event.EndTick,
	})
	return nil
}

func (l *TodoList) onResearchCompleted(_ context.Context, event *events.ResearchCompleted) error {
	l.todo.DeleteIf(event.VillageID, func(r Research) bool {
		return r.TroopType == event.TroopType
	})
	return nil
}

// onVillageConquered drops the research of a conquered village: conquest
// cancels it (EVENTMODELING_CORRECTIONS.md #4).
func (l *TodoList) onVillageConquered(_ context.Context, event *events.VillageConquered) error {
	l.todo.Delete(event.VillageID)
	return nil
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.ticks.Delete(event.WorldID)
	l.todo.DeleteWhere(func(item Research) bool { return item.WorldID == event.WorldID })
	return nil
}
