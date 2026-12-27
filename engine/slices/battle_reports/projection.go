package battle_reports

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/world"
	"slices"
	"sort"
	"strconv"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "battle_reports"

// Side is one party of a battle as the report shows it.
type Side struct {
	VillageID   uuid.UUID
	VillageName string
	PlayerID    uuid.UUID
	PlayerName  string // "Nature" for an oasis's animals
	TileID      int    // the village's map tile, for its karte link; 0 unknown
	// FirstUnit is the first of the ten unit types of the side's tribe,
	// the columns of its table (Legionnaire, Clubswinger, Phalanx, Rat);
	// 0 when unknown.
	FirstUnit support.TroopType
	Troops    support.Troops // before the battle
	Losses    support.Troops
}

// Units are the ten unit types of the side's table, in order; nil when
// the tribe is unknown.
func (s Side) Units() []support.TroopType {
	if s.FirstUnit == 0 {
		return nil
	}
	units := make([]support.TroopType, 10)
	for i := range units {
		units[i] = s.FirstUnit + support.TroopType(i)
	}
	return units
}

// FirstUnitOf is the first unit type of t's tribe block (units come in
// tens: 1-10 Roman, 11-20 Teuton, 21-30 Gaul, 31-40 nature, 41-50 Natar).
func FirstUnitOf(t support.TroopType) support.TroopType {
	return support.TroopType((int(t)-1)/10*10 + 1)
}

// NatureName is the owner of the oases' animals, as the legacy's Nature
// account (uid 2) appears in reports.
const NatureName = "Nature"

// Defences is what a scouting party saw of the defences (legacy spy
// option 2): wall, Residence or Palace, crannies.
type Defences struct {
	WallLevel      int
	ResidenceLevel int
	PalaceLevel    int
	CrannyCapacity int64
}

// BuildingHit is one building the catapults hit, as the report names it
// ("<building> damaged from level X to level Y", or destroyed at 0).
type BuildingHit struct {
	Slot int
	Type support.BuildingType
	From int
	To   int
}

// Report is one battle, or scouting mission, as a player sees it.
type Report struct {
	ReportID       uuid.UUID
	WorldID        uuid.UUID
	Tick           int64
	Raid           bool
	Scout          bool
	AttackerWon    bool
	Attacker       Side
	Defender       Side
	Reinforcements []Side
	Loot           support.Resources
	Carry          int64 // what the attacker's survivors can carry, the bounty's limit
	WallDamage     int
	WallFrom       int // the wall's level before the battle
	BuildingDamage map[int]int
	ForPlayer      uuid.UUID // whose list it is in
	AttackerSide   bool      // whether that player attacked
	Read           bool      // that player opened it (ReportRead)
	Archived       bool      // in that player's Plus archive (ReportArchived)

	// Catapults and chiefs (Automation::sendunitsComplete $info_cat,
	// $info_chief): the slots hit, and what the chiefs achieved.
	CatapultTargets []int
	BuildingHits    []BuildingHit // the damage per slot, with the building's name and levels
	ChiefOutcome    support.ChiefOutcome
	LoyaltyBefore   int
	LoyaltyAfter    int
	Conquered       bool

	// Scouting (legacy report types 18-21): what the party found, by the
	// option sent, when a scout survived to tell; TroopsFound is what the
	// defender had, own troops and reinforcements together. Detected is
	// whether the defender noticed (had scouts); only then does the
	// defender get the report.
	ScoutOption    support.ScoutOption
	Detected       bool
	ScoutsSurvived bool
	ResourcesFound support.Resources
	TroopsFound    support.Troops
	Defences       *Defences
}

// Title is the report's line in the list: "<attacker> attacks <defender>",
// a raid too (Automation's addNotice topics), or "scouts".
func (r Report) Title() string {
	verb := "attacks"
	if r.Scout {
		verb = "scouts"
	}
	return r.Attacker.VillageName + " " + verb + " " + r.Defender.VillageName
}

// ChiefMessage is the chiefs' line of the report, as the legacy wrote it.
func (r Report) ChiefMessage() string {
	switch r.ChiefOutcome {
	case support.ChiefRaid:
		return "Could not reduce cultural points during raid"
	case support.ChiefNoCulturePoints:
		return "Not enough culture points."
	case support.ChiefCannotTakeOver:
		return "You cant take over this village."
	case support.ChiefResidenceStanding:
		return "The Palace/Residence isn't destroyed!"
	case support.ChiefLoyaltyLowered:
		return "The loyalty was lowered from " + strconv.Itoa(r.LoyaltyBefore) + " to " + strconv.Itoa(r.LoyaltyAfter) + "."
	case support.ChiefConquered:
		return "Inhabitants of " + r.Defender.VillageName + " village decided to join your empire."
	}
	return ""
}

type villageInfo struct {
	playerID  uuid.UUID
	name      string
	tileID    int
	firstUnit support.TroopType
	worldID   uuid.UUID
	types     map[int]support.BuildingType // the buildings standing, for the catapult rows
	levels    map[int]int
}

var (
	mu       sync.RWMutex
	villages = make(map[uuid.UUID]villageInfo)
	reports  = make(map[uuid.UUID][]Report) // player → reports, newest last
	players  = make(map[uuid.UUID]string)   // player → name
	worlds   = make(map[uuid.UUID]*world.World)
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onWorldCreated),
		cqrs.OnEvent(p.onPlayerJoinedWorld),
		cqrs.OnEvent(p.onVillageCreated),
		cqrs.OnEvent(p.onVillageConquered),
		cqrs.OnEvent(p.onBuildingCompleted),
		cqrs.OnEvent(p.onBuildingDemolished),
		cqrs.OnEvent(p.onBuildingDestroyed),
		cqrs.OnEvent(p.onOasisAnimalsSpawned),
		cqrs.OnEvent(p.onBattleResolved),
		cqrs.OnEvent(p.onSpyMissionCompleted),
		cqrs.OnEvent(p.onReportRead),
		cqrs.OnEvent(p.onReportDeleted),
		cqrs.OnEvent(func(_ context.Context, e *events.ReportArchived) error {
			archive(e.PlayerID, e.ReportID, true)
			return nil
		}),
		cqrs.OnEvent(func(_ context.Context, e *events.ReportUnarchived) error {
			archive(e.PlayerID, e.ReportID, false)
			return nil
		}),
		cqrs.OnEvent(p.onWorldEnded),
	)
}

// OasisName is an unoccupied oasis as its reports name it: the legacy's
// odata.name, capitalised unlike the map's and the movements' "Unoccupied
// oasis" (support.OasisName, the lang file's UNOCCUOASIS).
const OasisName = "Unoccupied Oasis"

// onOasisAnimalsSpawned names an oasis for the reports of the raids on it;
// nobody owns it, so only the attacker gets those reports.
func (p *projector) onOasisAnimalsSpawned(_ context.Context, event *events.OasisAnimalsSpawned) error {
	mu.Lock()
	defer mu.Unlock()
	villages[event.OasisID] = villageInfo{name: OasisName, tileID: event.TileID, firstUnit: support.Rat, worldID: event.WorldID, types: make(map[int]support.BuildingType), levels: make(map[int]int)}
	return nil
}

func NewProjection() projection.Definition {
	processor := NewProjector()
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: Reset}
}

func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	villages = make(map[uuid.UUID]villageInfo)
	reports = make(map[uuid.UUID][]Report)
	players = make(map[uuid.UUID]string)
	worlds = make(map[uuid.UUID]*world.World)
	return nil
}

func (p *projector) onWorldCreated(_ context.Context, event *events.WorldCreated) error {
	mu.Lock()
	defer mu.Unlock()
	worlds[event.WorldID] = world.NewWorld(2*event.MapSize + 1)
	return nil
}

func (p *projector) onPlayerJoinedWorld(_ context.Context, event *events.PlayerJoinedWorld) error {
	mu.Lock()
	defer mu.Unlock()
	players[event.PlayerID] = event.Username
	return nil
}

// tileID is the map tile at coord, 0 when the world is unknown.
func tileID(worldID uuid.UUID, coord world.Coordinate) int {
	w, ok := worlds[worldID]
	if !ok {
		return 0
	}
	c, err := w.GetCoordinate(coord.X(), coord.Y())
	if err != nil {
		return 0
	}
	return w.Id(c)
}

// firstUnitOf is the first unit of the tribe's ten.
func firstUnitOf(tribe support.Tribe) support.TroopType {
	switch tribe {
	case support.Roman:
		return support.Legionnaire
	case support.Teutons:
		return support.Clubswinger
	case support.Gual:
		return support.Phalanx
	}
	return 0
}

func (p *projector) onVillageCreated(_ context.Context, event *events.VillageCreated) error {
	mu.Lock()
	defer mu.Unlock()
	v := villageInfo{playerID: event.PlayerID, name: event.Name, tileID: tileID(event.WorldID, event.Coordinate), firstUnit: firstUnitOf(event.Tribe), worldID: event.WorldID, types: make(map[int]support.BuildingType), levels: make(map[int]int)}
	for i, t := range event.ResourceFieldLayout {
		v.types[i+1] = t
	}
	villages[event.VillageID] = v
	return nil
}

func setLevel(villageID uuid.UUID, slot int, t support.BuildingType, level int) {
	mu.Lock()
	defer mu.Unlock()
	v, ok := villages[villageID]
	if !ok || slot < 1 || slot > 40 {
		return
	}
	if t != 0 {
		v.types[slot] = t
	}
	v.levels[slot] = level
	if level == 0 && slot > 18 {
		delete(v.types, slot)
	}
}

func (p *projector) onBuildingCompleted(_ context.Context, event *events.BuildingCompleted) error {
	setLevel(event.VillageID, event.Slot, event.BuildingType, event.NewLevel)
	return nil
}

func (p *projector) onBuildingDemolished(_ context.Context, event *events.BuildingDemolished) error {
	setLevel(event.VillageID, event.Slot, event.BuildingType, event.ToLevel)
	return nil
}

func (p *projector) onBuildingDestroyed(_ context.Context, event *events.BuildingDestroyed) error {
	setLevel(event.VillageID, event.Slot, event.BuildingType, event.ToLevel)
	return nil
}

// buildingHits names the buildings the catapults hit, from the levels as
// they stand when the battle is recorded (the BuildingDestroyed events
// follow it): every slot targeted, an undamaged one with From == To.
func buildingHits(v villageInfo, targets []int, damage map[int]int) []BuildingHit {
	slots := map[int]bool{}
	for _, slot := range targets {
		if slot > 0 {
			slots[slot] = true
		}
	}
	for slot := range damage {
		slots[slot] = true
	}
	var hits []BuildingHit
	for slot := range slots {
		from := v.levels[slot]
		hits = append(hits, BuildingHit{Slot: slot, Type: v.types[slot], From: from, To: max(from-damage[slot], 0)})
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].Slot < hits[j].Slot })
	return hits
}

func (p *projector) onVillageConquered(_ context.Context, event *events.VillageConquered) error {
	mu.Lock()
	defer mu.Unlock()
	if v, ok := villages[event.VillageID]; ok {
		v.playerID = event.NewOwnerID
		villages[event.VillageID] = v
	}
	return nil
}

// side is a village's party in a report; the lock is held by the caller.
func side(villageID uuid.UUID, v villageInfo, player uuid.UUID, troops, losses support.Troops) Side {
	name := players[player]
	if v.firstUnit == support.Rat {
		name = NatureName
	}
	return Side{VillageID: villageID, VillageName: v.name, PlayerID: player, PlayerName: name, TileID: v.tileID, FirstUnit: v.firstUnit, Troops: troops, Losses: losses}
}

// splitDefence parts the defending troops as the report tables do: the
// village's own tribe in the defender's table, every other tribe's in a
// reinforcement table of its own, by tribe (Notice/1.tpl's $defArray).
// Reinforcements of the defender's own tribe count in its table: the
// battle sums the stationed troops with the village's.
func splitDefence(defender Side) (Side, []Side) {
	if defender.FirstUnit == 0 {
		return defender, nil
	}
	own := defender
	own.Troops, own.Losses = support.Troops{}, support.Troops{}
	byTribe := map[support.TroopType]*Side{}
	var order []support.TroopType
	for tt, n := range defender.Troops {
		first := FirstUnitOf(tt)
		if first == defender.FirstUnit {
			own.Troops[tt] = n
			if l := defender.Losses[tt]; l > 0 {
				own.Losses[tt] = l
			}
			continue
		}
		r, ok := byTribe[first]
		if !ok {
			r = &Side{FirstUnit: first, Troops: support.Troops{}, Losses: support.Troops{}}
			byTribe[first] = r
			order = append(order, first)
		}
		r.Troops[tt] = n
		if l := defender.Losses[tt]; l > 0 {
			r.Losses[tt] = l
		}
	}
	slices.Sort(order)
	var reinforcements []Side
	for _, first := range order {
		reinforcements = append(reinforcements, *byTribe[first])
	}
	return own, reinforcements
}

// carry is what the troops can carry home.
func carry(troops support.Troops) int64 {
	var total int64
	for tt, n := range troops {
		if stats, ok := support.UnitStatsOf(tt); ok {
			total += int64(stats.Capacity) * n
		}
	}
	return total
}

func (p *projector) onBattleResolved(_ context.Context, event *events.BattleResolved) error {
	mu.Lock()
	defer mu.Unlock()
	attacker := villages[event.AttackerVillage]
	defender := villages[event.DefenderVillage]
	base := Report{
		ReportID:        event.BattleID,
		WorldID:         event.WorldID,
		Tick:            event.ResolvedTick,
		Raid:            event.Raid,
		AttackerWon:     event.AttackerWon,
		Attacker:        side(event.AttackerVillage, attacker, event.AttackerPlayer, event.AttackerTroopsBefore, diff(event.AttackerTroopsBefore, event.AttackerTroopsAfter)),
		Loot:            event.ResourcesLooted,
		Carry:           carry(event.AttackerTroopsAfter),
		WallDamage:      event.WallDamage,
		WallFrom:        defender.levels[support.WallSlot],
		BuildingDamage:  event.BuildingDamage,
		BuildingHits:    buildingHits(defender, event.CatapultTargets, event.BuildingDamage),
		CatapultTargets: event.CatapultTargets,
		ChiefOutcome:    event.ChiefOutcome,
		LoyaltyBefore:   event.LoyaltyBefore,
		LoyaltyAfter:    event.LoyaltyAfter,
		Conquered:       event.Conquered,
	}
	base.Defender, base.Reinforcements = splitDefence(side(event.DefenderVillage, defender, defender.playerID, event.DefenderTroopsBefore, diff(event.DefenderTroopsBefore, event.DefenderTroopsAfter)))
	// The defender is who owns the village as the battle is recorded: a
	// conquest in this very battle moves it only afterwards
	// (VillageConquered follows BattleResolved), so the previous owner
	// gets this report and the new owner the ones from then on.
	deliver(base, event.AttackerPlayer, defender.playerID)
	return nil
}

func (p *projector) onSpyMissionCompleted(_ context.Context, event *events.SpyMissionCompleted) error {
	mu.Lock()
	defer mu.Unlock()
	attacker := villages[event.AttackerVillage]
	defender := villages[event.DefenderVillage]
	base := Report{
		ReportID:       event.MissionID,
		WorldID:        event.WorldID,
		Tick:           event.ResolvedTick,
		Scout:          true,
		AttackerWon:    event.Success,
		Attacker:       side(event.AttackerVillage, attacker, event.AttackerPlayer, event.ScoutsSent, event.ScoutsLost),
		ScoutOption:    event.Option,
		Detected:       event.Detected,
		ScoutsSurvived: event.Success,
		ResourcesFound: event.ResourcesFound,
		TroopsFound:    event.TroopsFound,
	}
	base.Defender, base.Reinforcements = splitDefence(side(event.DefenderVillage, defender, event.DefenderPlayer, event.TroopsFound, nil))
	if event.DefensesFound {
		base.Defences = &Defences{WallLevel: event.WallLevel, ResidenceLevel: event.ResidenceLevel, PalaceLevel: event.PalaceLevel, CrannyCapacity: event.CrannyCapacity}
	}
	// The defender only learns of scouts its own scouts noticed and hurt
	// (Automation.php:2222-2237: notices 20/21 need $defspy and a non-zero
	// casualty; a loss ratio rounding to 0 tells the defender nothing).
	defenderPlayer := event.DefenderPlayer
	if !event.Detected || !anyLost(event.ScoutsLost) {
		defenderPlayer = uuid.Nil
	}
	deliver(base, event.AttackerPlayer, defenderPlayer)
	return nil
}

func anyLost(troops support.Troops) bool {
	for _, n := range troops {
		if n > 0 {
			return true
		}
	}
	return false
}

// deliver files the report for the attacker and the defender; the lock is
// held by the caller.
func deliver(base Report, attacker, defender uuid.UUID) {
	for _, player := range []uuid.UUID{attacker, defender} {
		if player == uuid.Nil || (player == defender && player == attacker && base.AttackerSide) {
			continue
		}
		rep := base
		rep.ForPlayer = player
		rep.AttackerSide = player == attacker
		reports[player] = append(reports[player], rep)
		if attacker == defender {
			return // the same player on both sides gets one report
		}
	}
}

func diff(before, after support.Troops) support.Troops {
	losses := make(support.Troops)
	for tt, n := range before {
		if lost := n - after[tt]; lost > 0 {
			losses[tt] = lost
		}
	}
	return losses
}

// onReportRead marks the player's copy of the report read.
func (p *projector) onReportRead(_ context.Context, event *events.ReportRead) error {
	mu.Lock()
	defer mu.Unlock()
	for i, r := range reports[event.PlayerID] {
		if r.ReportID == event.ReportID {
			reports[event.PlayerID][i].Read = true
		}
	}
	return nil
}

// archive moves the player's copy of the report into the archive or out.
func archive(player, report uuid.UUID, archived bool) {
	mu.Lock()
	defer mu.Unlock()
	for i, r := range reports[player] {
		if r.ReportID == report {
			reports[player][i].Archived = archived
		}
	}
}

// onReportDeleted takes the report out of the player's list.
func (p *projector) onReportDeleted(_ context.Context, event *events.ReportDeleted) error {
	mu.Lock()
	defer mu.Unlock()
	reports[event.PlayerID] = slices.DeleteFunc(reports[event.PlayerID], func(r Report) bool { return r.ReportID == event.ReportID })
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	for player, list := range reports {
		kept := list[:0]
		for _, r := range list {
			if r.WorldID != event.WorldID {
				kept = append(kept, r)
			}
		}
		reports[player] = kept
	}
	for id, v := range villages {
		if v.worldID == event.WorldID {
			delete(villages, id)
		}
	}
	return nil
}

// Query asks for a player's reports, newest first; with ReportID set, for
// one report.
type Query struct {
	PlayerID uuid.UUID
	ReportID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.PlayerID.String() + "|" + q.ReportID.String()) }

type ReadModel struct {
	Data []Report
	// Unread counts the player's reports not opened yet, for the "(new)"
	// marks' header icon (header.tpl's unread notices).
	Unread int
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	var out []Report
	unread := 0
	for _, r := range reports[query.PlayerID] {
		if !r.Read {
			unread++
		}
		if query.ReportID == uuid.Nil || r.ReportID == query.ReportID {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Tick > out[j].Tick })
	return &ReadModel{Data: out, Unread: unread}, nil
}
