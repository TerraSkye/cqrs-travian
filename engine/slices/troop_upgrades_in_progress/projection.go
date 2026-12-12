package troop_upgrades_in_progress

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
const ProjectionName = "troop_upgrades_in_progress"

// Upgrade is a smithy upgrade in progress.
type Upgrade struct {
	WorldID     uuid.UUID
	VillageID   uuid.UUID
	TroopType   support.TroopType
	UpgradeType support.SmithyUpgradeType
	NewLevel    int
	EndTick     int64
}

// upgradeQueue identifies one of a village's two smithy queues: the
// Blacksmith (weapon) and the Armoury (armor) run independently of each
// other, each with at most one active upgrade.
type upgradeQueue struct {
	villageID   uuid.UUID
	upgradeType support.SmithyUpgradeType
}

// TodoList lists the smithy upgrades in progress, until they are recorded as
// completed.
type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[upgradeQueue, Upgrade]
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[upgradeQueue, Upgrade]()}
}

// NewProjection keeps list up to date.
func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onTroopUpgradeStarted),
		cqrs.OnEvent(list.onTroopUpgradeCompleted),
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

// Claim leases the upgrades whose EndTick is reached.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Upgrade], error) {
	return l.todo.Claim(ctx, req, func(u Upgrade) bool {
		return u.EndTick <= l.ticks.Get(u.WorldID)
	})
}

func (l *TodoList) onTroopUpgradeStarted(ctx context.Context, event *events.TroopUpgradeStarted) error {
	l.todo.Put(ctx, upgradeQueue{villageID: event.VillageID, upgradeType: event.UpgradeType}, Upgrade{
		WorldID:     event.WorldID,
		VillageID:   event.VillageID,
		TroopType:   event.TroopType,
		UpgradeType: event.UpgradeType,
		NewLevel:    event.ToLevel,
		EndTick:     event.EndTick,
	})
	return nil
}

func (l *TodoList) onTroopUpgradeCompleted(_ context.Context, event *events.TroopUpgradeCompleted) error {
	l.todo.Delete(upgradeQueue{villageID: event.VillageID, upgradeType: event.UpgradeType})
	return nil
}

// onVillageConquered drops the upgrades of a conquered village: conquest
// resets the smithies (legacy abdata).
func (l *TodoList) onVillageConquered(_ context.Context, event *events.VillageConquered) error {
	l.todo.DeleteWhere(func(u Upgrade) bool { return u.VillageID == event.VillageID })
	return nil
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.ticks.Delete(event.WorldID)
	l.todo.DeleteWhere(func(item Upgrade) bool { return item.WorldID == event.WorldID })
	return nil
}
