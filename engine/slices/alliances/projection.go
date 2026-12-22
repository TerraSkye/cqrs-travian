package alliances

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"strings"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "alliances"

// MaxNews is how many news lines an alliance keeps (news.tpl showed the
// whole table; the legacy log grew without bound).
const MaxNews = 100

type player struct {
	worldID    uuid.UUID
	username   string
	allianceID uuid.UUID
}

type village struct {
	playerID uuid.UUID
	types    [41]support.BuildingType
	levels   [41]int
}

type member struct {
	permissions support.AlliancePermissions
	title       string
	joinedTick  int64
	order       int // joining order, to break population ties as the legacy's id desc did
}

type invitation struct {
	allianceID uuid.UUID
	inviterID  uuid.UUID
	inviteeID  uuid.UUID
	sentTick   int64
}

type relation struct {
	proposerID uuid.UUID
	targetID   uuid.UUID
	kind       support.DiplomacyType
	status     support.DiplomacyStatus
}

type alliance struct {
	worldID     uuid.UUID
	name        string
	tag         string
	description string
	notice      string
	leaderID    uuid.UUID
	disbanded   bool
	members     map[uuid.UUID]*member
	joined      int
	invitations map[uuid.UUID]*invitation
	news        []NewsEntry
}

var (
	mu          sync.RWMutex
	alliances   = make(map[uuid.UUID]*alliance)
	players     = make(map[uuid.UUID]*player)
	villages    = make(map[uuid.UUID]*village)
	invitations = make(map[uuid.UUID]*invitation) // every pending invitation, by ID
	relations   = make(map[uuid.UUID]*relation)   // every live diplomacy row, by ID
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onPlayerJoinedWorld),
		cqrs.OnEvent(p.onVillageCreated),
		cqrs.OnEvent(p.onBuildingCompleted),
		cqrs.OnEvent(p.onBuildingDemolished),
		cqrs.OnEvent(p.onBuildingDestroyed),
		cqrs.OnEvent(p.onAllianceCreated),
		cqrs.OnEvent(p.onAllianceRenamed),
		cqrs.OnEvent(p.onDescriptionUpdated),
		cqrs.OnEvent(p.onInvitationSent),
		cqrs.OnEvent(p.onInvitationAccepted),
		cqrs.OnEvent(p.onInvitationDeclined),
		cqrs.OnEvent(p.onMemberJoined),
		cqrs.OnEvent(p.onRoleChanged),
		cqrs.OnEvent(p.onMemberLeft),
		cqrs.OnEvent(p.onMemberKicked),
		cqrs.OnEvent(p.onDiplomacyChanged),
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
	alliances = make(map[uuid.UUID]*alliance)
	players = make(map[uuid.UUID]*player)
	villages = make(map[uuid.UUID]*village)
	invitations = make(map[uuid.UUID]*invitation)
	relations = make(map[uuid.UUID]*relation)
	return nil
}

func (p *projector) onPlayerJoinedWorld(_ context.Context, event *events.PlayerJoinedWorld) error {
	mu.Lock()
	defer mu.Unlock()
	if pl, ok := players[event.PlayerID]; ok {
		pl.username = event.Username
		pl.worldID = event.WorldID
		return nil
	}
	players[event.PlayerID] = &player{worldID: event.WorldID, username: event.Username}
	return nil
}

func (p *projector) onVillageCreated(_ context.Context, event *events.VillageCreated) error {
	mu.Lock()
	defer mu.Unlock()
	v := &village{playerID: event.PlayerID}
	for i, t := range event.ResourceFieldLayout {
		v.types[i+1] = t
	}
	villages[event.VillageID] = v
	if _, ok := players[event.PlayerID]; !ok {
		players[event.PlayerID] = &player{worldID: event.WorldID}
	}
	return nil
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

func setLevel(villageID uuid.UUID, slot int, buildingType support.BuildingType, level int) {
	if slot < 1 || slot > 40 {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	v, ok := villages[villageID]
	if !ok {
		return
	}
	v.types[slot] = buildingType
	v.levels[slot] = level
	if level == 0 && slot > 18 {
		v.types[slot] = 0
	}
}

func (p *projector) onAllianceCreated(_ context.Context, event *events.AllianceCreated) error {
	mu.Lock()
	defer mu.Unlock()
	a := get(event.AllianceID)
	a.worldID = event.WorldID
	a.name = event.Name
	a.tag = event.Tag
	a.description = event.Description
	a.leaderID = event.FounderID
	a.log(event.Tick, said("The alliance has been founded by "), who(event.FounderID), said("."))
	return nil
}

func (p *projector) onAllianceRenamed(_ context.Context, event *events.AllianceRenamed) error {
	mu.Lock()
	defer mu.Unlock()
	a := get(event.AllianceID)
	a.name = event.NewName
	a.tag = event.NewTag
	a.log(event.Tick, who(event.ChangedBy), said(" has changed the alliance name."))
	return nil
}

func (p *projector) onDescriptionUpdated(_ context.Context, event *events.AllianceDescriptionUpdated) error {
	mu.Lock()
	defer mu.Unlock()
	a := get(event.AllianceID)
	a.description = event.NewDescription
	a.notice = event.NewNotice
	a.log(event.Tick, who(event.ChangedBy), said(" has changed the alliance description."))
	return nil
}

func (p *projector) onInvitationSent(_ context.Context, event *events.AllianceInvitationSent) error {
	mu.Lock()
	defer mu.Unlock()
	a := get(event.AllianceID)
	inv := &invitation{allianceID: event.AllianceID, inviterID: event.InviterID, inviteeID: event.InviteeID, sentTick: event.SentTick}
	a.invitations[event.InvitationID] = inv
	invitations[event.InvitationID] = inv
	a.log(event.SentTick, who(event.InviterID), said(" has invited "), who(event.InviteeID), said(" into the alliance."))
	return nil
}

func (p *projector) onInvitationAccepted(_ context.Context, event *events.AllianceInvitationAccepted) error {
	mu.Lock()
	defer mu.Unlock()
	delete(get(event.AllianceID).invitations, event.InvitationID)
	delete(invitations, event.InvitationID)
	return nil
}

func (p *projector) onInvitationDeclined(_ context.Context, event *events.AllianceInvitationDeclined) error {
	mu.Lock()
	defer mu.Unlock()
	a := get(event.AllianceID)
	delete(a.invitations, event.InvitationID)
	delete(invitations, event.InvitationID)
	if event.Withdrawn {
		a.log(event.Tick, who(event.DeclinedByID), said(" has deleted the invitation for "), who(event.PlayerID), said("."))
	} else {
		a.log(event.Tick, who(event.PlayerID), said(" has rejected the invitation."))
	}
	return nil
}

func (p *projector) onMemberJoined(_ context.Context, event *events.AllianceMemberJoined) error {
	mu.Lock()
	defer mu.Unlock()
	a := get(event.AllianceID)
	a.joined++
	a.members[event.PlayerID] = &member{permissions: event.Permissions, title: event.Title, joinedTick: event.Tick, order: a.joined}
	if pl, ok := players[event.PlayerID]; ok {
		pl.allianceID = event.AllianceID
	} else {
		players[event.PlayerID] = &player{worldID: event.WorldID, allianceID: event.AllianceID}
	}
	if event.PlayerID != a.leaderID {
		a.log(event.Tick, who(event.PlayerID), said(" has joined the alliance."))
	}
	return nil
}

func (p *projector) onRoleChanged(_ context.Context, event *events.AllianceRoleChanged) error {
	mu.Lock()
	defer mu.Unlock()
	a := get(event.AllianceID)
	if m, ok := a.members[event.PlayerID]; ok {
		m.permissions = event.NewPermissions
		m.title = event.NewTitle
	}
	a.log(event.Tick, who(event.ChangedBy), said(" has changed permissions of "), who(event.PlayerID), said("."))
	return nil
}

func (p *projector) onMemberLeft(_ context.Context, event *events.AllianceMemberLeft) error {
	mu.Lock()
	defer mu.Unlock()
	a := get(event.AllianceID)
	a.remove(event.PlayerID)
	a.promote(event.NewLeaderID)
	a.log(event.Tick, who(event.PlayerID), said(" has quit the alliance."))
	return nil
}

func (p *projector) onMemberKicked(_ context.Context, event *events.AllianceMemberKicked) error {
	mu.Lock()
	defer mu.Unlock()
	a := get(event.AllianceID)
	a.remove(event.PlayerID)
	a.promote(event.NewLeaderID)
	a.log(event.Tick, who(event.PlayerID), said(" has been expelled from the alliance by "), who(event.KickedByID), said("."))
	return nil
}

func (p *projector) onDiplomacyChanged(_ context.Context, event *events.AllianceDiplomacyChanged) error {
	mu.Lock()
	defer mu.Unlock()
	actor := get(event.AllianceID)
	other := get(event.TargetAllianceID)
	switch event.Status {
	case support.DiplomacyOffered:
		relations[event.DiplomacyID] = &relation{proposerID: event.AllianceID, targetID: event.TargetAllianceID, kind: event.NewRelation, status: support.DiplomacyOffered}
		verb := map[support.DiplomacyType]string{
			support.DiplomacyAlly: "offered a confederation to",
			support.DiplomacyNAP:  "offered non-aggression pact to",
			support.DiplomacyWar:  "declared war to",
		}[event.NewRelation]
		line := []NewsPart{actor.part(event.AllianceID), said(" " + verb + " "), other.part(event.TargetAllianceID), said(".")}
		actor.log(event.Tick, line...)
		other.log(event.Tick, line...)
	case support.DiplomacyAccepted:
		r, ok := relations[event.DiplomacyID]
		if !ok {
			r = &relation{proposerID: event.ProposerAllianceID, targetID: event.AllianceID, kind: event.NewRelation}
			relations[event.DiplomacyID] = r
		}
		r.status = support.DiplomacyAccepted
		line := []NewsPart{actor.part(event.AllianceID), said(" accepted the " + describe(r.kind) + " of "), other.part(event.TargetAllianceID), said(".")}
		actor.log(event.Tick, line...)
		other.log(event.Tick, line...)
	case support.DiplomacyDeclined, support.DiplomacyCancelled, support.DiplomacyEnded:
		kind := event.OldRelation
		if r, ok := relations[event.DiplomacyID]; ok {
			kind = r.kind
		}
		delete(relations, event.DiplomacyID)
		verb := map[support.DiplomacyStatus]string{
			support.DiplomacyDeclined:  "declined",
			support.DiplomacyCancelled: "withdrew",
			support.DiplomacyEnded:     "ended",
		}[event.Status]
		line := []NewsPart{actor.part(event.AllianceID), said(" " + verb + " the " + describe(kind) + " with "), other.part(event.TargetAllianceID), said(".")}
		actor.log(event.Tick, line...)
		other.log(event.Tick, line...)
	}
	return nil
}

func describe(t support.DiplomacyType) string {
	switch t {
	case support.DiplomacyAlly:
		return "confederation"
	case support.DiplomacyNAP:
		return "non-aggression pact"
	case support.DiplomacyWar:
		return "war"
	}
	return "relationship"
}

func (p *projector) onAllianceDisbanded(_ context.Context, event *events.AllianceDisbanded) error {
	mu.Lock()
	defer mu.Unlock()
	a := get(event.AllianceID)
	a.disbanded = true
	for id := range a.invitations {
		delete(invitations, id)
	}
	a.invitations = make(map[uuid.UUID]*invitation)
	for id, r := range relations {
		if r.proposerID == event.AllianceID || r.targetID == event.AllianceID {
			delete(relations, id)
		}
	}
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	for id, a := range alliances {
		if a.worldID == event.WorldID {
			for inv := range a.invitations {
				delete(invitations, inv)
			}
			for rid, r := range relations {
				if r.proposerID == id || r.targetID == id {
					delete(relations, rid)
				}
			}
			delete(alliances, id)
		}
	}
	for id, pl := range players {
		if pl.worldID == event.WorldID {
			delete(players, id)
		}
	}
	for id, v := range villages {
		if _, ok := players[v.playerID]; !ok {
			delete(villages, id)
		}
	}
	return nil
}

// get returns the alliance's record, creating it; the caller holds mu.
func get(id uuid.UUID) *alliance {
	a, ok := alliances[id]
	if !ok {
		a = &alliance{members: make(map[uuid.UUID]*member), invitations: make(map[uuid.UUID]*invitation)}
		alliances[id] = a
	}
	return a
}

// name is a player's username, or their ID when unknown; the caller
// holds mu.
func name(id uuid.UUID) string {
	if pl, ok := players[id]; ok && pl.username != "" {
		return pl.username
	}
	if id == uuid.Nil {
		return "?"
	}
	return id.String()
}

// said, who and part are the pieces of a news line: plain text, a
// player (linked to the profile, as the legacy notices were), an alliance
// (linked to its overview).
func said(text string) NewsPart { return NewsPart{Text: text} }

func who(id uuid.UUID) NewsPart { return NewsPart{Text: name(id), PlayerID: id} }

func (a *alliance) part(id uuid.UUID) NewsPart { return NewsPart{Text: a.name, AllianceID: id} }

func (a *alliance) log(tick int64, parts ...NewsPart) {
	var text strings.Builder
	for _, p := range parts {
		text.WriteString(p.Text)
	}
	a.news = append([]NewsEntry{{Tick: tick, Text: text.String(), Parts: parts}}, a.news...)
	if len(a.news) > MaxNews {
		a.news = a.news[:MaxNews]
	}
}

func (a *alliance) remove(playerID uuid.UUID) {
	delete(a.members, playerID)
	if pl, ok := players[playerID]; ok {
		pl.allianceID = uuid.Nil
	}
}

func (a *alliance) promote(id uuid.UUID) {
	if id == uuid.Nil {
		return
	}
	if m, ok := a.members[id]; ok {
		m.permissions = support.AllPermissions
		m.title = support.LeaderTitle
	}
	a.leaderID = id
}

// population and villageCount of a player; the caller holds mu.
func population(playerID uuid.UUID) (pop, count int) {
	for _, v := range villages {
		if v.playerID != playerID {
			continue
		}
		count++
		for slot := 1; slot <= 40; slot++ {
			if v.types[slot] != 0 {
				pop += support.Population(v.types[slot], v.levels[slot])
			}
		}
	}
	return pop, count
}

// embassyLevel is the player's highest Embassy over their villages, as
// Automation::updateMax took it; the caller holds mu.
func embassyLevel(playerID uuid.UUID) int {
	level := 0
	for _, v := range villages {
		if v.playerID != playerID {
			continue
		}
		for slot := 19; slot <= 40; slot++ {
			if v.types[slot] == support.Embassy && v.levels[slot] > level {
				level = v.levels[slot]
			}
		}
	}
	return level
}
