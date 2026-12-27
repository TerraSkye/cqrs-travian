// Package troops_en_route is a todo list: every party of troops on its way
// from a Rally Point, first to its target (due at arrival) and then, for
// attackers and scouts, home again (due when the survivors are back), or,
// after a conquest, to be recorded as stationed in the taken village. It
// also keeps what the battle needs to know about the attacker and the
// defender beyond the defender's own stream: tribe, population, weapon
// levels, Brewery, great celebration, villages and free expansion slots
// (the attacker's culture points are a calculation the processor reads
// from culture_points). The troop_movement processor works it off.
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
	// Conquered: the party took the village and stays there; the attacking
	// village has to record it.
	Conquered Phase = "conquered"
)

// Movement is a party of troops on its way.
type Movement struct {
	WorldID         uuid.UUID
	MovementID      uuid.UUID
	FromVillageID   uuid.UUID
	FromPlayerID    uuid.UUID
	ToVillageID     uuid.UUID
	TargetIsOasis   bool // ToVillageID is an unoccupied oasis's id
	ToX, ToY        int
	Troops          support.Troops // on the way: sent, then the survivors
	Resources       support.Resources
	MovementType    support.MovementType
	CatapultTarget  support.BuildingType
	CatapultTarget2 support.BuildingType
	TwoCatapultRows bool
	ScoutOption     support.ScoutOption
	// Recalled: stationed reinforcements sent back home (Phase
	// Returning from the start), not a party the village sent out.
	Recalled bool
	Phase    Phase
	DueTick  int64
	travel   int64

	// Side-loaded at claim time, as the attacker's and defender's players
	// and villages are then.
	AttackerTribe              support.Tribe
	AttackerPop                int // the attacking player's population, all villages
	WeaponLevels               map[support.TroopType]int
	BreweryLevel               int
	AttackerCelebrating        bool // a great celebration in the attacking village
	AttackerVillages           int
	AttackerFreeExpansionSlots int // of the attacking village
	DefenderPop                int // the defending player's population, all villages
	DefenderVillages           int
	DefenderPlayerID           uuid.UUID // who owns the target village now
	CurrentTick                int64
}

type village struct {
	playerID       uuid.UUID
	tribe          support.Tribe
	types          [41]support.BuildingType
	levels         [41]int
	weaponLevels   map[support.TroopType]int
	celebrationEnd int64 // of a great celebration, 0 for none
	expansionsUsed int   // settler parties out, villages founded or conquered from here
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

func (v *village) expansionSlots() int {
	slots := 0
	for slot := 1; slot <= 40; slot++ {
		slots += support.ExpansionSlots(v.types[slot], v.levels[slot])
	}
	return slots
}

type TodoList struct {
	ticks infra.WorldTicks
	todo  *infra.TodoList[uuid.UUID, Movement]

	mu            sync.Mutex
	villages      map[uuid.UUID]*village
	settleParties map[uuid.UUID]uuid.UUID // settler movement → village it left
}

func NewTodoList() *TodoList {
	l := &TodoList{todo: infra.NewTodoList[uuid.UUID, Movement]()}
	l.reset()
	return l
}

func (l *TodoList) reset() {
	l.villages = make(map[uuid.UUID]*village)
	l.settleParties = make(map[uuid.UUID]uuid.UUID)
}

func NewProjection(list *TodoList) projection.Definition {
	processor := cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(list.onVillageCreated),
		cqrs.OnEvent(list.onVillageConquered),
		cqrs.OnEvent(list.onBuildingCompleted),
		cqrs.OnEvent(list.onBuildingDemolished),
		cqrs.OnEvent(list.onBuildingDestroyed),
		cqrs.OnEvent(list.onWallDamaged),
		cqrs.OnEvent(list.onTroopUpgradeCompleted),
		cqrs.OnEvent(list.onCelebrationStarted),
		cqrs.OnEvent(list.onCelebrationCompleted),
		cqrs.OnEvent(list.onTroopsSent),
		cqrs.OnEvent(list.onReinforcementArrived),
		cqrs.OnEvent(list.onReinforcementRecalled),
		cqrs.OnEvent(list.onTroopsTurnedBack),
		cqrs.OnEvent(list.onBattleResolved),
		cqrs.OnEvent(list.onSpyMissionCompleted),
		cqrs.OnEvent(list.onTroopsReturned),
		cqrs.OnEvent(list.onConquestCompleted),
		cqrs.OnEvent(list.onTick),
		cqrs.OnEvent(list.onWorldEnded),
	)
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: list.Reset}
}

func (l *TodoList) Reset(context.Context) error {
	l.mu.Lock()
	l.reset()
	l.mu.Unlock()
	l.ticks.Reset()
	l.todo.Reset()
	return nil
}

// Claim leases the movements that are due, each with the attacker's and
// the defender's villages and players as they are now and the current
// tick.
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
			m.AttackerPop = l.playerPopulation(v.playerID)
			m.BreweryLevel = v.typeLevel(support.Brewery)
			m.WeaponLevels = make(map[support.TroopType]int, len(v.weaponLevels))
			for tt, n := range v.weaponLevels {
				m.WeaponLevels[tt] = n
			}
			m.AttackerCelebrating = v.celebrationEnd > m.CurrentTick
			m.AttackerVillages = l.playerVillages(v.playerID)
			m.AttackerFreeExpansionSlots = max(v.expansionSlots()-v.expansionsUsed, 0)
		}
		if v, ok := l.villages[m.ToVillageID]; ok {
			m.DefenderPlayerID = v.playerID
			m.DefenderPop = l.playerPopulation(v.playerID)
			m.DefenderVillages = l.playerVillages(v.playerID)
		}
	}
	return claimed, err
}

func (l *TodoList) playerPopulation(playerID uuid.UUID) int {
	pop := 0
	for _, v := range l.villages {
		if v.playerID == playerID {
			pop += v.population()
		}
	}
	return pop
}

func (l *TodoList) playerVillages(playerID uuid.UUID) int {
	n := 0
	for _, v := range l.villages {
		if v.playerID == playerID {
			n++
		}
	}
	return n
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

func (l *TodoList) onVillageConquered(_ context.Context, event *events.VillageConquered) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if v, ok := l.villages[event.VillageID]; ok {
		v.playerID = event.NewOwnerID
		v.tribe = event.Tribe
		v.weaponLevels = make(map[support.TroopType]int)
		v.celebrationEnd = 0
	}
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

func (l *TodoList) onCelebrationStarted(_ context.Context, event *events.CelebrationStarted) error {
	if event.Type != support.GreatCelebration {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if v, ok := l.villages[event.VillageID]; ok {
		v.celebrationEnd = event.EndTick
	}
	return nil
}

func (l *TodoList) onCelebrationCompleted(_ context.Context, event *events.CelebrationCompleted) error {
	if event.Type != support.GreatCelebration {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if v, ok := l.villages[event.VillageID]; ok {
		v.celebrationEnd = 0
	}
	return nil
}

func (l *TodoList) onTroopsSent(ctx context.Context, event *events.TroopsSent) error {
	switch event.MovementType {
	case support.MovementAttack, support.MovementRaid, support.MovementReinforce, support.MovementSpy:
	case support.MovementSettle:
		l.mu.Lock()
		if v, ok := l.villages[event.FromVillageID]; ok {
			v.expansionsUsed++
		}
		l.settleParties[event.MovementID] = event.FromVillageID
		l.mu.Unlock()
		return nil // settlers have their own list
	default:
		return nil // merchants have their own list
	}
	l.todo.Put(ctx, event.MovementID, Movement{
		WorldID:         event.WorldID,
		MovementID:      event.MovementID,
		FromVillageID:   event.FromVillageID,
		ToVillageID:     event.ToVillageID,
		TargetIsOasis:   event.TargetIsOasis,
		ToX:             event.ToX,
		ToY:             event.ToY,
		Troops:          event.Troops,
		MovementType:    event.MovementType,
		CatapultTarget:  event.CatapultTarget,
		CatapultTarget2: event.CatapultTarget2,
		TwoCatapultRows: event.TwoCatapultRows,
		ScoutOption:     event.ScoutOption,
		Phase:           ToTarget,
		DueTick:         event.ArrivalTick,
		travel:          event.ArrivalTick - event.DepartureTick,
	})
	return nil
}

func (l *TodoList) onReinforcementArrived(_ context.Context, event *events.ReinforcementArrived) error {
	// A conquering party is stationed under its attack's movement; only a
	// reinforcement's own arrival ends its movement.
	l.todo.DeleteIf(event.MovementID, func(m Movement) bool { return m.MovementType == support.MovementReinforce })
	return nil
}

func (l *TodoList) onReinforcementRecalled(ctx context.Context, event *events.ReinforcementRecalled) error {
	l.todo.Put(ctx, event.ReturnMovementID, Movement{
		WorldID:       event.WorldID,
		MovementID:    event.ReturnMovementID,
		FromVillageID: event.FromVillageID,
		ToVillageID:   event.ToVillageID,
		Troops:        event.Troops,
		MovementType:  support.MovementReinforce,
		Recalled:      true,
		Phase:         Returning,
		DueTick:       event.ReturnTick,
	})
	return nil
}

// onTroopsTurnedBack sends a called-back party home: it never arrives.
func (l *TodoList) onTroopsTurnedBack(ctx context.Context, event *events.TroopsTurnedBack) error {
	l.todo.Update(ctx, event.MovementID, func(m *Movement) {
		m.Phase = Returning
		m.DueTick = event.ReturnTick
	})
	return nil
}

func alive(troops support.Troops) bool {
	for _, n := range troops {
		if n > 0 {
			return true
		}
	}
	return false
}

func (l *TodoList) onBattleResolved(ctx context.Context, event *events.BattleResolved) error {
	if event.Conquered {
		l.todo.Update(ctx, event.MovementID, func(m *Movement) {
			m.Phase = Conquered
			m.Troops = stationed(event.AttackerTroopsAfter)
			m.Resources = support.Resources{}
			m.DueTick = event.ResolvedTick
		})
		return nil
	}
	if !alive(event.AttackerTroopsAfter) {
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

// stationed is what stays in a conquered village: the survivors but the
// chief that settled there (Automation::sendunitsComplete addEnforce2 with
// one chief fewer).
func stationed(survivors support.Troops) support.Troops {
	out := make(support.Troops)
	settled := false
	for tt, n := range survivors {
		if n <= 0 {
			continue
		}
		if support.IsChief(tt) && !settled {
			n--
			settled = true
		}
		if n > 0 {
			out[tt] = n
		}
	}
	return out
}

func (l *TodoList) onSpyMissionCompleted(ctx context.Context, event *events.SpyMissionCompleted) error {
	survivors := make(support.Troops)
	for tt, n := range event.ScoutsSent {
		if left := n - event.ScoutsLost[tt]; left > 0 {
			survivors[tt] = left
		}
	}
	if !alive(survivors) {
		l.todo.Delete(event.MovementID)
		return nil
	}
	l.todo.Update(ctx, event.MovementID, func(m *Movement) {
		m.Phase = Returning
		m.Troops = survivors
		m.DueTick = event.ResolvedTick + m.travel
	})
	return nil
}

func (l *TodoList) onTroopsReturned(_ context.Context, event *events.TroopsReturned) error {
	l.todo.Delete(event.MovementID)
	l.mu.Lock()
	defer l.mu.Unlock()
	if villageID, ok := l.settleParties[event.MovementID]; ok {
		if v, ok := l.villages[villageID]; ok && v.expansionsUsed > 0 {
			v.expansionsUsed--
		}
		delete(l.settleParties, event.MovementID)
	}
	return nil
}

func (l *TodoList) onConquestCompleted(_ context.Context, event *events.ConquestCompleted) error {
	l.todo.Delete(event.MovementID)
	l.mu.Lock()
	defer l.mu.Unlock()
	if v, ok := l.villages[event.VillageID]; ok {
		v.expansionsUsed++
	}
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
