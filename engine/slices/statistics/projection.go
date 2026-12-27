package statistics

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"sort"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "statistics"

// PageSize is how many rows a ranking page shows (Ranking.php:171-174,
// Templates/Ranking/overview.tpl:38).
const PageSize = 20

// Player is one player's line in the rankings.
type Player struct {
	PlayerID uuid.UUID
	WorldID  uuid.UUID
	Name     string
	Tribe    support.Tribe
	// AllianceID and AllianceTag are the player's alliance (the users.alliance
	// column), for the Alliance column of the ranking; Nil / "" without one.
	AllianceID  uuid.UUID
	AllianceTag string
	// Villages counts the player's villages (vdata rows with type != 99,
	// Ranking.php:229-233); Population sums their inhabitants
	// (Ranking.php:224-228).
	Villages   int
	Population int64
	// AttackPoints is users.apall, DefencePoints users.dpall: the upkeep
	// of the troops the player killed while attacking and while defending
	// (Automation.php:1711-1762). RaidedResources is users.RR, the
	// resources the player's troops carried home (Automation.php:2397).
	AttackPoints    int64
	DefencePoints   int64
	RaidedResources int64
	// WeekAttack and WeekDefence are users.ap and dp: the attack and
	// defence points since the last weekly medals (MedalsAwarded, which
	// also resets RaidedResources, as Automation.php:4489 did).
	WeekAttack  int64
	WeekDefence int64
	// Ranks are 1-based; 0 while the player is not ranked.
	PopulationRank int
	AttackRank     int
	DefenceRank    int
}

// Alliance is an alliance's points (alidata): Aap and Adp all-time, ap,
// dp and RR of the week, earned by its members while they belong to it
// (Automation.php:1764-1774, 2399-2400) and reset by the weekly medals.
type Alliance struct {
	AllianceID      uuid.UUID
	Tag             string
	AttackPoints    int64
	DefencePoints   int64
	WeekAttack      int64
	WeekDefence     int64
	RaidedResources int64
	seq             int // founding order, the stand-in for alidata.id
}

// Village is one village's line in the village ranking.
type Village struct {
	VillageID  uuid.UUID
	WorldID    uuid.UUID
	PlayerID   uuid.UUID
	Name       string
	Coordinate world.Coordinate
	Population int64
	Rank       int
}

type playerState struct {
	Player
	joined  bool // PlayerJoinedWorld seen: only those are ranked
	joinSeq int  // order of first sight, the stand-in for users.id
}

type slot struct {
	building support.BuildingType
	level    int
}

type villageState struct {
	Village
	slots map[int]slot
}

type worldState struct {
	players   map[uuid.UUID]*playerState
	villages  map[uuid.UUID]*villageState
	alliances map[uuid.UUID]string // alliance → tag
	allies    map[uuid.UUID]*Alliance
	seq       int
	dirty     bool
	// ranked player ids, best first, after rank()
	byPopulation, byAttack, byDefence []uuid.UUID
	villagesByPopulation              []uuid.UUID
}

var (
	mu     sync.RWMutex
	worlds = make(map[uuid.UUID]*worldState)
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onPlayerJoinedWorld),
		cqrs.OnEvent(p.onMedalsAwarded),
		cqrs.OnEvent(p.onVillageCreated),
		cqrs.OnEvent(p.onVillageRenamed),
		cqrs.OnEvent(p.onVillageFounded),
		cqrs.OnEvent(p.onBuildingCompleted),
		cqrs.OnEvent(p.onBuildingDemolished),
		cqrs.OnEvent(p.onBuildingDestroyed),
		cqrs.OnEvent(p.onBattleResolved),
		cqrs.OnEvent(p.onVillageConquered),
		cqrs.OnEvent(p.onAllianceCreated),
		cqrs.OnEvent(p.onAllianceMemberJoined),
		cqrs.OnEvent(p.onAllianceMemberLeft),
		cqrs.OnEvent(p.onAllianceMemberKicked),
		cqrs.OnEvent(p.onAllianceRenamed),
		cqrs.OnEvent(p.onAllianceDisbanded),
		cqrs.OnEvent(p.onWorldEnded),
	)
}

func NewProjection() projection.Definition {
	processor := NewProjector()
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: Reset}
}

func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	worlds = make(map[uuid.UUID]*worldState)
	return nil
}

func worldOf(id uuid.UUID) *worldState {
	w, ok := worlds[id]
	if !ok {
		w = &worldState{players: make(map[uuid.UUID]*playerState), villages: make(map[uuid.UUID]*villageState), alliances: make(map[uuid.UUID]string), allies: make(map[uuid.UUID]*Alliance)}
		worlds[id] = w
	}
	return w
}

func (w *worldState) player(id uuid.UUID) *playerState {
	p, ok := w.players[id]
	if !ok {
		w.seq++
		p = &playerState{Player: Player{PlayerID: id}, joinSeq: w.seq}
		w.players[id] = p
	}
	return p
}

func (p *projector) onPlayerJoinedWorld(_ context.Context, event *events.PlayerJoinedWorld) error {
	mu.Lock()
	defer mu.Unlock()
	w := worldOf(event.WorldID)
	pl := w.player(event.PlayerID)
	pl.WorldID = event.WorldID
	pl.Name = event.Username
	pl.Tribe = event.Tribe
	pl.joined = true
	w.dirty = true
	return nil
}

func (p *projector) onVillageCreated(_ context.Context, event *events.VillageCreated) error {
	mu.Lock()
	defer mu.Unlock()
	w := worldOf(event.WorldID)
	if _, exists := w.villages[event.VillageID]; exists {
		return nil
	}
	v := &villageState{
		Village: Village{VillageID: event.VillageID, WorldID: event.WorldID, PlayerID: event.PlayerID, Name: event.Name, Coordinate: event.Coordinate},
		slots:   make(map[int]slot),
	}
	for i, t := range event.ResourceFieldLayout {
		if t != 0 {
			v.slots[i+1] = slot{building: t}
		}
	}
	w.villages[event.VillageID] = v
	owner := w.player(event.PlayerID)
	owner.WorldID = event.WorldID
	owner.Villages++
	if owner.Tribe == "" {
		owner.Tribe = event.Tribe
	}
	w.dirty = true
	return nil
}

// onVillageFounded only matters when the settled village's VillageCreated
// was not seen (found_village emits both); it adds the village without
// fields.
func (p *projector) onVillageFounded(_ context.Context, event *events.VillageFounded) error {
	mu.Lock()
	defer mu.Unlock()
	w := worldOf(event.WorldID)
	if _, exists := w.villages[event.VillageID]; exists {
		return nil
	}
	w.villages[event.VillageID] = &villageState{
		Village: Village{VillageID: event.VillageID, WorldID: event.WorldID, PlayerID: event.PlayerID, Name: event.Name, Coordinate: event.Coordinate},
		slots:   make(map[int]slot),
	}
	owner := w.player(event.PlayerID)
	owner.WorldID = event.WorldID
	owner.Villages++
	w.dirty = true
	return nil
}

// setLevel moves the village's and its owner's population by the
// difference the building's new level makes (support.Population).
func (w *worldState) setLevel(villageID uuid.UUID, slotNo int, building support.BuildingType, level int) {
	v, ok := w.villages[villageID]
	if !ok {
		return
	}
	old := v.slots[slotNo]
	delta := int64(support.Population(building, level) - support.Population(old.building, old.level))
	v.slots[slotNo] = slot{building: building, level: level}
	v.Population += delta
	if owner, ok := w.players[v.PlayerID]; ok {
		owner.Population += delta
	}
	w.dirty = true
}

func (p *projector) onBuildingCompleted(_ context.Context, event *events.BuildingCompleted) error {
	mu.Lock()
	defer mu.Unlock()
	worldOf(event.WorldID).setLevel(event.VillageID, event.Slot, event.BuildingType, event.NewLevel)
	return nil
}

func (p *projector) onBuildingDemolished(_ context.Context, event *events.BuildingDemolished) error {
	mu.Lock()
	defer mu.Unlock()
	worldOf(event.WorldID).setLevel(event.VillageID, event.Slot, event.BuildingType, event.ToLevel)
	return nil
}

func (p *projector) onBuildingDestroyed(_ context.Context, event *events.BuildingDestroyed) error {
	mu.Lock()
	defer mu.Unlock()
	worldOf(event.WorldID).setLevel(event.VillageID, event.Slot, event.BuildingType, event.ToLevel)
	return nil
}

// killedUpkeep is the points one side earns: every unit the other side
// lost, weighted by its upkeep ('pop' in unitdata.php; Automation.php:
// 1716-1725 for the attacker, 1734-1737 for the defender). Heroes (six
// points each, lines 1727-1728 and 1739) are not modelled.
func killedUpkeep(before, after support.Troops) int64 {
	var points int64
	for tt, n := range before {
		if lost := n - after[tt]; lost > 0 {
			points += lost * int64(tt.Upkeep())
		}
	}
	return points
}

func (p *projector) onBattleResolved(_ context.Context, event *events.BattleResolved) error {
	mu.Lock()
	defer mu.Unlock()
	w := worldOf(event.WorldID)
	var loot int64
	for _, r := range event.ResourcesLooted {
		loot += r
	}
	// DefenderTroopsBefore/After cover the village's own troops and the
	// reinforcements stationed there (troop_arrival), as the legacy's
	// $owndead + $alldead do (Automation.php:1716-1725).
	if event.AttackerPlayer != uuid.Nil {
		attacker := w.player(event.AttackerPlayer)
		attacker.WorldID = event.WorldID
		points := killedUpkeep(event.DefenderTroopsBefore, event.DefenderTroopsAfter)
		attacker.AttackPoints += points
		attacker.WeekAttack += points
		attacker.RaidedResources += loot
		if a, ok := w.allies[attacker.AllianceID]; ok {
			a.AttackPoints += points
			a.WeekAttack += points
			a.RaidedResources += loot
		}
	}
	// Defence points go to the attacked village's owner only, not to the
	// players whose reinforcements fought (Automation.php:1752-1756).
	if v, ok := w.villages[event.DefenderVillage]; ok {
		defender := w.player(v.PlayerID)
		points := killedUpkeep(event.AttackerTroopsBefore, event.AttackerTroopsAfter)
		defender.DefencePoints += points
		defender.WeekDefence += points
		// The robbed lose what was carried off (users.RR and alidata.RR
		// go down, Automation.php:2396-2399).
		defender.RaidedResources -= loot
		if a, ok := w.allies[defender.AllianceID]; ok {
			a.DefencePoints += points
			a.WeekDefence += points
			a.RaidedResources -= loot
		}
	}
	w.dirty = true
	return nil
}

// onMedalsAwarded starts the week's points again.
func (p *projector) onMedalsAwarded(_ context.Context, event *events.MedalsAwarded) error {
	mu.Lock()
	defer mu.Unlock()
	w := worldOf(event.WorldID)
	for _, player := range w.players {
		player.WeekAttack, player.WeekDefence, player.RaidedResources = 0, 0, 0
	}
	for _, a := range w.allies {
		a.WeekAttack, a.WeekDefence, a.RaidedResources = 0, 0, 0
	}
	return nil
}

func (p *projector) onVillageConquered(_ context.Context, event *events.VillageConquered) error {
	mu.Lock()
	defer mu.Unlock()
	w := worldOf(event.WorldID)
	v, ok := w.villages[event.VillageID]
	if !ok {
		return nil
	}
	if old, ok := w.players[v.PlayerID]; ok {
		old.Villages--
		old.Population -= v.Population
	}
	v.PlayerID = event.NewOwnerID
	owner := w.player(event.NewOwnerID)
	owner.WorldID = event.WorldID
	owner.Villages++
	owner.Population += v.Population
	w.dirty = true
	return nil
}

// join and leave keep the players' alliance column (users.alliance).
func (w *worldState) join(playerID, allianceID uuid.UUID) {
	pl := w.player(playerID)
	pl.AllianceID = allianceID
	pl.AllianceTag = w.alliances[allianceID]
}

func (w *worldState) leave(playerID uuid.UUID) {
	if pl, ok := w.players[playerID]; ok {
		pl.AllianceID = uuid.Nil
		pl.AllianceTag = ""
	}
}

func (p *projector) onAllianceCreated(_ context.Context, event *events.AllianceCreated) error {
	mu.Lock()
	defer mu.Unlock()
	w := worldOf(event.WorldID)
	w.alliances[event.AllianceID] = event.Tag
	w.seq++
	w.allies[event.AllianceID] = &Alliance{AllianceID: event.AllianceID, Tag: event.Tag, seq: w.seq}
	w.join(event.FounderID, event.AllianceID)
	return nil
}

func (p *projector) onAllianceMemberJoined(_ context.Context, event *events.AllianceMemberJoined) error {
	mu.Lock()
	defer mu.Unlock()
	worldOf(event.WorldID).join(event.PlayerID, event.AllianceID)
	return nil
}

func (p *projector) onAllianceMemberLeft(_ context.Context, event *events.AllianceMemberLeft) error {
	mu.Lock()
	defer mu.Unlock()
	worldOf(event.WorldID).leave(event.PlayerID)
	return nil
}

func (p *projector) onAllianceMemberKicked(_ context.Context, event *events.AllianceMemberKicked) error {
	mu.Lock()
	defer mu.Unlock()
	worldOf(event.WorldID).leave(event.PlayerID)
	return nil
}

func (p *projector) onAllianceRenamed(_ context.Context, event *events.AllianceRenamed) error {
	mu.Lock()
	defer mu.Unlock()
	w := worldOf(event.WorldID)
	w.alliances[event.AllianceID] = event.NewTag
	if a, ok := w.allies[event.AllianceID]; ok {
		a.Tag = event.NewTag
	}
	for _, pl := range w.players {
		if pl.AllianceID == event.AllianceID {
			pl.AllianceTag = event.NewTag
		}
	}
	return nil
}

func (p *projector) onAllianceDisbanded(_ context.Context, event *events.AllianceDisbanded) error {
	mu.Lock()
	defer mu.Unlock()
	w := worldOf(event.WorldID)
	delete(w.alliances, event.AllianceID)
	delete(w.allies, event.AllianceID)
	for id, pl := range w.players {
		if pl.AllianceID == event.AllianceID {
			w.leave(id)
		}
	}
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	delete(worlds, event.WorldID)
	return nil
}

// rank orders the world's players once after a change, as the legacy's
// queries did on every page load:
//
//   - by population: totalpop DESC, totalvillages DESC, userid DESC
//     (Ranking.php:244)
//   - by attack points: apall DESC, pop DESC, userid DESC (Ranking.php:384)
//   - by defence points: dpall DESC, pop DESC, userid DESC (Ranking.php:428)
//
// userid DESC puts the newest account first on a tie; joinSeq stands in
// for the auto-increment id. Only players who joined the world are ranked
// (the legacy listed users with a tribe, Ranking.php:265-266).
func (w *worldState) rank() {
	if !w.dirty {
		return
	}
	w.dirty = false
	ids := make([]uuid.UUID, 0, len(w.players))
	for id, p := range w.players {
		if p.joined {
			ids = append(ids, id)
		}
	}
	w.byPopulation = w.sorted(ids, func(a, b *playerState) int {
		return cmp3(b.Population-a.Population, int64(b.Villages-a.Villages), int64(b.joinSeq-a.joinSeq))
	})
	w.byAttack = w.sorted(ids, func(a, b *playerState) int {
		return cmp3(b.AttackPoints-a.AttackPoints, b.Population-a.Population, int64(b.joinSeq-a.joinSeq))
	})
	w.byDefence = w.sorted(ids, func(a, b *playerState) int {
		return cmp3(b.DefencePoints-a.DefencePoints, b.Population-a.Population, int64(b.joinSeq-a.joinSeq))
	})
	for i, id := range w.byPopulation {
		w.players[id].PopulationRank = i + 1
	}
	for i, id := range w.byAttack {
		w.players[id].AttackRank = i + 1
	}
	for i, id := range w.byDefence {
		w.players[id].DefenceRank = i + 1
	}

	villages := make([]uuid.UUID, 0, len(w.villages))
	for id, v := range w.villages {
		if owner, ok := w.players[v.PlayerID]; ok && owner.joined {
			villages = append(villages, id)
		}
	}
	sort.SliceStable(villages, func(i, j int) bool {
		a, b := w.villages[villages[i]], w.villages[villages[j]]
		if a.Population != b.Population {
			return a.Population > b.Population
		}
		return a.Name < b.Name
	})
	for i, id := range villages {
		w.villages[id].Rank = i + 1
	}
	w.villagesByPopulation = villages
}

func (w *worldState) sorted(ids []uuid.UUID, less func(a, b *playerState) int) []uuid.UUID {
	out := append([]uuid.UUID(nil), ids...)
	sort.SliceStable(out, func(i, j int) bool { return less(w.players[out[i]], w.players[out[j]]) < 0 })
	return out
}

func cmp3(a, b, c int64) int {
	switch {
	case a != 0:
		return sign(a)
	case b != 0:
		return sign(b)
	default:
		return sign(c)
	}
}

func sign(n int64) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

func (p *projector) onVillageRenamed(_ context.Context, event *events.VillageRenamed) error {
	mu.Lock()
	defer mu.Unlock()
	if v, ok := worldOf(event.WorldID).villages[event.VillageID]; ok {
		v.Name = event.NewName
		worldOf(event.WorldID).dirty = true
	}
	return nil
}
