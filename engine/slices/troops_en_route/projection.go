// Package troops_en_route is a todo list: every party of troops on its way
// from a Rally Point, first to its target (due at arrival) and then, for
// attackers, home again (due when the survivors are back). It also keeps
// what the battle needs to know about the attacker's village: tribe,
// population, weapon levels and Brewery. The troop_movement processor
// works it off.
package troops_en_route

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

const ProjectionName = "troops_en_route"

// Phase is where the troops are.
type Phase string

const (
	ToTarget  Phase = "to_target"
	Returning Phase = "returning"
)

// Movement is a party of troops on its way.
type Movement struct {
	WorldID        uuid.UUID
	MovementID     uuid.UUID
	FromVillageID  uuid.UUID
	FromPlayerID   uuid.UUID
	ToVillageID    uuid.UUID
	Troops         support.Troops // on the way: sent, then the survivors
	Resources      support.Resources
	MovementType   support.MovementType
	CatapultTarget support.BuildingType
	Phase          Phase
	DueTick        int64
	travel         int64
	AttackerTribe  support.Tribe
	AttackerPop    int
	WeaponLevels   map[support.TroopType]int
	BreweryLevel   int
	CurrentTick    int64
}

type village struct {
	playerID     uuid.UUID
	tribe        support.Tribe
	types        [41]support.BuildingType
	levels       [41]int
	weaponLevels map[support.TroopType]int
}

func (v *village) population() int {
	pop := 0
	for slot := 1; slot <= 40; slot++ {
		if v.types[slot] != 0 {
			pop += support.Population(v.types[slot], v.levels[slot])
		}
	}
	return pop
}

func (v *village) typeLevel(t support.BuildingType) int {
	level := 0
	for slot := 1; slot <= 40; slot++ {
		if v.types[slot] == t && v.levels[slot] > level {
			level = v.levels[slot]
		}
	}
	return level
}

type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[uuid.UUID, Movement]

	mu       sync.Mutex
	villages map[uuid.UUID]*village
}

func NewTodoList() *TodoList {
	return &TodoList{todo: infra.NewTodoList[uuid.UUID, Movement](), villages: make(map[uuid.UUID]*village)}
}

func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onVillageCreated),
		cqrs.OnEvent(list.onBuildingCompleted),
		cqrs.OnEvent(list.onBuildingDemolished),
		cqrs.OnEvent(list.onBuildingDestroyed),
		cqrs.OnEvent(list.onWallDamaged),
		cqrs.OnEvent(list.onTroopUpgradeCompleted),
		cqrs.OnEvent(list.onTroopsSent),
		cqrs.OnEvent(list.onReinforcementArrived),
		cqrs.OnEvent(list.onBattleResolved),
		cqrs.OnEvent(list.onTroopsReturned),
		cqrs.OnEvent(list.onTick),
		cqrs.OnEvent(list.onWorldEnded),
	)
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: list.Reset}
}

func (l *TodoList) Reset(context.Context) error {
	l.mu.Lock()
	l.villages = make(map[uuid.UUID]*village)
	l.mu.Unlock()
	l.ticks.Reset()
	l.todo.Reset()
	return nil
}

// Claim leases the movements that are due, each with the attacker's
// village as it is now and the current tick.
func (l *TodoList) Claim(ctx context.Context, req automation.ClaimRequest) ([]infra.Todo[Movement], error) {
	claimed, err := l.todo.Claim(ctx, req, func(m Movement) bool { return m.DueTick <= l.ticks.Get(m.WorldID) })
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range claimed {
		m := &claimed[i].Item
		m.CurrentTick = l.ticks.Get(m.WorldID)
		if v, ok := l.villages[m.FromVillageID]; ok {
			m.FromPlayerID = v.playerID
			m.AttackerTribe = v.tribe
			m.AttackerPop = v.population()
			m.BreweryLevel = v.typeLevel(support.Brewery)
			m.WeaponLevels = make(map[support.TroopType]int, len(v.weaponLevels))
			for tt, n := range v.weaponLevels {
				m.WeaponLevels[tt] = n
			}
		}
	}
	return claimed, err
}

func (l *TodoList) onVillageCreated(_ context.Context, event *events.VillageCreated) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	v := &village{playerID: event.PlayerID, tribe: event.Tribe, weaponLevels: make(map[support.TroopType]int)}
	for i, t := range event.ResourceFieldLayout {
		v.types[i+1] = t
	}
	l.villages[event.VillageID] = v
	return nil
}

func (l *TodoList) setLevel(villageID uuid.UUID, slot int, t support.BuildingType, level int) {
	if slot < 1 || slot > 40 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	v, ok := l.villages[villageID]
	if !ok {
		return
	}
	if t != 0 {
		v.types[slot] = t
	}
	v.levels[slot] = level
	if level == 0 && slot > 18 {
		v.types[slot] = 0
	}
}

func (l *TodoList) onBuildingCompleted(_ context.Context, event *events.BuildingCompleted) error {
	l.setLevel(event.VillageID, event.Slot, event.BuildingType, event.NewLevel)
	return nil
}

func (l *TodoList) onBuildingDemolished(_ context.Context, event *events.BuildingDemolished) error {
	l.setLevel(event.VillageID, event.Slot, event.BuildingType, event.ToLevel)
	return nil
}

func (l *TodoList) onBuildingDestroyed(_ context.Context, event *events.BuildingDestroyed) error {
	l.setLevel(event.VillageID, event.Slot, event.BuildingType, event.ToLevel)
	return nil
}

func (l *TodoList) onWallDamaged(_ context.Context, event *events.WallDamaged) error {
	l.setLevel(event.VillageID, support.WallSlot, 0, event.NewLevel)
	return nil
}

func (l *TodoList) onTroopUpgradeCompleted(_ context.Context, event *events.TroopUpgradeCompleted) error {
	if event.UpgradeType != support.WeaponUpgrade {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if v, ok := l.villages[event.VillageID]; ok {
		v.weaponLevels[event.TroopType] = event.NewLevel
	}
	return nil
}

func (l *TodoList) onTroopsSent(ctx context.Context, event *events.TroopsSent) error {
	switch event.MovementType {
	case support.MovementAttack, support.MovementRaid, support.MovementReinforce:
	default:
		return nil // settlers and merchants have their own lists
	}
	l.todo.Put(ctx, event.MovementID, Movement{
		WorldID:        event.WorldID,
		MovementID:     event.MovementID,
		FromVillageID:  event.FromVillageID,
		ToVillageID:    event.ToVillageID,
		Troops:         event.Troops,
		MovementType:   event.MovementType,
		CatapultTarget: event.CatapultTarget,
		Phase:          ToTarget,
		DueTick:        event.ArrivalTick,
		travel:         event.ArrivalTick - event.DepartureTick,
	})
	return nil
}

func (l *TodoList) onReinforcementArrived(_ context.Context, event *events.ReinforcementArrived) error {
	l.todo.Delete(event.MovementID)
	return nil
}

func (l *TodoList) onBattleResolved(ctx context.Context, event *events.BattleResolved) error {
	alive := int64(0)
	for _, n := range event.AttackerTroopsAfter {
		alive += n
	}
	if alive <= 0 {
		l.todo.Delete(event.MovementID)
		return nil
	}
	l.todo.Update(ctx, event.MovementID, func(m *Movement) {
		m.Phase = Returning
		m.Troops = event.AttackerTroopsAfter
		m.Resources = event.ResourcesLooted
		m.DueTick = event.ResolvedTick + m.travel
	})
	return nil
}

func (l *TodoList) onTroopsReturned(_ context.Context, event *events.TroopsReturned) error {
	l.todo.Delete(event.MovementID)
	return nil
}

func (l *TodoList) onTick(_ context.Context, event *events.Tick) error {
	l.ticks.Set(event.WorldID, event.TickCount)
	return nil
}

func (l *TodoList) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	l.ticks.Delete(event.WorldID)
	l.todo.DeleteWhere(func(m Movement) bool { return m.WorldID == event.WorldID })
	return nil
}
