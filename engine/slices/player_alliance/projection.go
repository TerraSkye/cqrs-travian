package player_alliance

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "player_alliance"

type membership struct {
	worldID     uuid.UUID
	allianceID  uuid.UUID
	permissions support.AlliancePermissions
	title       string
	isLeader    bool
}

var (
	mu      sync.RWMutex
	members = make(map[uuid.UUID]*membership) // player → membership
	leaders = make(map[uuid.UUID]uuid.UUID)   // alliance → leader
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onAllianceCreated),
		cqrs.OnEvent(p.onMemberJoined),
		cqrs.OnEvent(p.onRoleChanged),
		cqrs.OnEvent(p.onMemberLeft),
		cqrs.OnEvent(p.onMemberKicked),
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
	members = make(map[uuid.UUID]*membership)
	leaders = make(map[uuid.UUID]uuid.UUID)
	return nil
}

func (p *projector) onAllianceCreated(_ context.Context, event *events.AllianceCreated) error {
	mu.Lock()
	defer mu.Unlock()
	leaders[event.AllianceID] = event.FounderID
	if m, ok := members[event.FounderID]; ok && m.allianceID == event.AllianceID {
		m.isLeader = true
	}
	return nil
}

func (p *projector) onMemberJoined(_ context.Context, event *events.AllianceMemberJoined) error {
	mu.Lock()
	defer mu.Unlock()
	members[event.PlayerID] = &membership{
		worldID:     event.WorldID,
		allianceID:  event.AllianceID,
		permissions: event.Permissions,
		title:       event.Title,
		isLeader:    leaders[event.AllianceID] == event.PlayerID,
	}
	return nil
}

func (p *projector) onRoleChanged(_ context.Context, event *events.AllianceRoleChanged) error {
	mu.Lock()
	defer mu.Unlock()
	if m, ok := members[event.PlayerID]; ok && m.allianceID == event.AllianceID {
		m.permissions = event.NewPermissions
		m.title = event.NewTitle
	}
	return nil
}

func (p *projector) onMemberLeft(_ context.Context, event *events.AllianceMemberLeft) error {
	mu.Lock()
	defer mu.Unlock()
	remove(event.AllianceID, event.PlayerID)
	promote(event.AllianceID, event.NewLeaderID)
	return nil
}

func (p *projector) onMemberKicked(_ context.Context, event *events.AllianceMemberKicked) error {
	mu.Lock()
	defer mu.Unlock()
	remove(event.AllianceID, event.PlayerID)
	promote(event.AllianceID, event.NewLeaderID)
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	for id, m := range members {
		if m.worldID == event.WorldID {
			delete(leaders, m.allianceID)
			delete(members, id)
		}
	}
	return nil
}

func remove(allianceID, playerID uuid.UUID) {
	if m, ok := members[playerID]; ok && m.allianceID == allianceID {
		delete(members, playerID)
	}
}

func promote(allianceID, playerID uuid.UUID) {
	if playerID == uuid.Nil {
		return
	}
	leaders[allianceID] = playerID
	if m, ok := members[playerID]; ok && m.allianceID == allianceID {
		m.permissions = support.AllPermissions
		m.title = support.LeaderTitle
		m.isLeader = true
	}
}

// Query asks which alliance a player belongs to.
type Query struct {
	PlayerID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.PlayerID.String()) }

// ReadModel is the player's membership: Member is false and AllianceID
// uuid.Nil when they are in none (the legacy users.alliance = 0).
type ReadModel struct {
	Member      bool
	AllianceID  uuid.UUID
	Permissions support.AlliancePermissions
	Title       string
	IsLeader    bool
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	m, ok := members[query.PlayerID]
	if !ok {
		return &ReadModel{}, nil
	}
	return &ReadModel{Member: true, AllianceID: m.allianceID, Permissions: m.permissions, Title: m.title, IsLeader: m.isLeader}, nil
}
