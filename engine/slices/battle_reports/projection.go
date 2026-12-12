package battle_reports

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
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
	Troops      support.Troops // before the battle
	Losses      support.Troops
}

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
	WallDamage     int
	BuildingDamage map[int]int
	ForPlayer      uuid.UUID // whose list it is in
	AttackerSide   bool      // whether that player attacked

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
// "raids" or "scouts".
func (r Report) Title() string {
	verb := "attacks"
	switch {
	case r.Scout:
		verb = "scouts"
	case r.Raid:
		verb = "raids"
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
	playerID uuid.UUID
	name     string
	worldID  uuid.UUID
	types    map[int]support.BuildingType // the buildings standing, for the catapult rows
	levels   map[int]int
}

var (
	mu       sync.RWMutex
	villages = make(map[uuid.UUID]villageInfo)
	reports  = make(map[uuid.UUID][]Report) // player → reports, newest last
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onVillageCreated),
		cqrs.OnEvent(p.onVillageConquered),
		cqrs.OnEvent(p.onBuildingCompleted),
		cqrs.OnEvent(p.onBuildingDemolished),
		cqrs.OnEvent(p.onBuildingDestroyed),
		cqrs.OnEvent(p.onOasisAnimalsSpawned),
		cqrs.OnEvent(p.onBattleResolved),
		cqrs.OnEvent(p.onSpyMissionCompleted),
		cqrs.OnEvent(p.onWorldEnded),
	)
}

// onOasisAnimalsSpawned names an oasis for the reports of the raids on it
// (the legacy getOMInfo: "Unoccupied oasis"); nobody owns it, so only the
// attacker gets those reports.
func (p *projector) onOasisAnimalsSpawned(_ context.Context, event *events.OasisAnimalsSpawned) error {
	mu.Lock()
	defer mu.Unlock()
	villages[event.OasisID] = villageInfo{name: support.OasisName, worldID: event.WorldID, types: make(map[int]support.BuildingType), levels: make(map[int]int)}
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
	return nil
}

func (p *projector) onVillageCreated(_ context.Context, event *events.VillageCreated) error {
	mu.Lock()
	defer mu.Unlock()
	v := villageInfo{playerID: event.PlayerID, name: event.Name, worldID: event.WorldID, types: make(map[int]support.BuildingType), levels: make(map[int]int)}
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
// follow it).
func buildingHits(v villageInfo, damage map[int]int) []BuildingHit {
	var hits []BuildingHit
	for slot, lost := range damage {
		from := v.levels[slot]
		hits = append(hits, BuildingHit{Slot: slot, Type: v.types[slot], From: from, To: max(from-lost, 0)})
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
		Attacker:        Side{VillageID: event.AttackerVillage, VillageName: attacker.name, PlayerID: event.AttackerPlayer, Troops: event.AttackerTroopsBefore, Losses: diff(event.AttackerTroopsBefore, event.AttackerTroopsAfter)},
		Defender:        Side{VillageID: event.DefenderVillage, VillageName: defender.name, PlayerID: defender.playerID, Troops: event.DefenderTroopsBefore, Losses: diff(event.DefenderTroopsBefore, event.DefenderTroopsAfter)},
		Loot:            event.ResourcesLooted,
		WallDamage:      event.WallDamage,
		BuildingDamage:  event.BuildingDamage,
		BuildingHits:    buildingHits(defender, event.BuildingDamage),
		CatapultTargets: event.CatapultTargets,
		ChiefOutcome:    event.ChiefOutcome,
		LoyaltyBefore:   event.LoyaltyBefore,
		LoyaltyAfter:    event.LoyaltyAfter,
		Conquered:       event.Conquered,
	}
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
		Attacker:       Side{VillageID: event.AttackerVillage, VillageName: attacker.name, PlayerID: event.AttackerPlayer, Troops: event.ScoutsSent, Losses: event.ScoutsLost},
		Defender:       Side{VillageID: event.DefenderVillage, VillageName: defender.name, PlayerID: event.DefenderPlayer, Troops: event.TroopsFound},
		ScoutOption:    event.Option,
		Detected:       event.Detected,
		ScoutsSurvived: event.Success,
		ResourcesFound: event.ResourcesFound,
		TroopsFound:    event.TroopsFound,
	}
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
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	var out []Report
	for _, r := range reports[query.PlayerID] {
		if query.ReportID == uuid.Nil || r.ReportID == query.ReportID {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Tick > out[j].Tick })
	return &ReadModel{Data: out}, nil
}
