package battle_reports

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"sort"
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

// Report is one battle as a player sees it.
type Report struct {
	ReportID       uuid.UUID
	WorldID        uuid.UUID
	Tick           int64
	Raid           bool
	AttackerWon    bool
	Attacker       Side
	Defender       Side
	Reinforcements []Side
	Loot           support.Resources
	WallDamage     int
	BuildingDamage map[int]int
	ForPlayer      uuid.UUID // whose list it is in
	AttackerSide   bool      // whether that player attacked
}

// Title is the report's line in the list: "<attacker> attacks <defender>".
func (r Report) Title() string {
	verb := "attacks"
	if r.Raid {
		verb = "raids"
	}
	return r.Attacker.VillageName + " " + verb + " " + r.Defender.VillageName
}

type villageInfo struct {
	playerID uuid.UUID
	name     string
	worldID  uuid.UUID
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
		cqrs.OnEvent(p.onBattleResolved),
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
	villages = make(map[uuid.UUID]villageInfo)
	reports = make(map[uuid.UUID][]Report)
	return nil
}

func (p *projector) onVillageCreated(_ context.Context, event *events.VillageCreated) error {
	mu.Lock()
	defer mu.Unlock()
	villages[event.VillageID] = villageInfo{playerID: event.PlayerID, name: event.Name, worldID: event.WorldID}
	return nil
}

func (p *projector) onBattleResolved(_ context.Context, event *events.BattleResolved) error {
	mu.Lock()
	defer mu.Unlock()
	attacker := villages[event.AttackerVillage]
	defender := villages[event.DefenderVillage]
	base := Report{
		ReportID:       event.BattleID,
		WorldID:        event.WorldID,
		Tick:           event.ResolvedTick,
		Raid:           event.Raid,
		AttackerWon:    event.AttackerWon,
		Attacker:       Side{VillageID: event.AttackerVillage, VillageName: attacker.name, PlayerID: event.AttackerPlayer, Troops: event.AttackerTroopsBefore, Losses: diff(event.AttackerTroopsBefore, event.AttackerTroopsAfter)},
		Defender:       Side{VillageID: event.DefenderVillage, VillageName: defender.name, PlayerID: defender.playerID, Troops: event.DefenderTroopsBefore, Losses: diff(event.DefenderTroopsBefore, event.DefenderTroopsAfter)},
		Loot:           event.ResourcesLooted,
		WallDamage:     event.WallDamage,
		BuildingDamage: event.BuildingDamage,
	}
	readers := map[uuid.UUID]bool{event.AttackerPlayer: true, defender.playerID: true}
	for _, r := range readers {
		_ = r
	}
	for player := range readers {
		if player == uuid.Nil {
			continue
		}
		rep := base
		rep.ForPlayer = player
		rep.AttackerSide = player == event.AttackerPlayer
		reports[player] = append(reports[player], rep)
	}
	return nil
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
