package alliances

import (
	"context"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"errors"
	"sort"

	"github.com/google/uuid"
)

var ErrAllianceNotFound = errors.New("alliance does not exist")

// Member is a member as the overview lists them.
type Member struct {
	PlayerID     uuid.UUID
	Username     string
	Permissions  support.AlliancePermissions
	Title        string
	IsLeader     bool
	Population   int
	Villages     int
	EmbassyLevel int
	JoinedTick   int64
}

// Invitation is a pending invitation of the alliance.
type Invitation struct {
	InvitationID uuid.UUID
	InviterID    uuid.UUID
	InviteeID    uuid.UUID
	InviterName  string
	InviteeName  string
	SentTick     int64
}

// Relation is a diplomacy row the alliance is part of.
type Relation struct {
	DiplomacyID uuid.UUID
	ProposerID  uuid.UUID
	TargetID    uuid.UUID
	ProposerTag string
	TargetTag   string
	Type        support.DiplomacyType
	Status      support.DiplomacyStatus
}

// OtherID is the other alliance of the row.
func (r Relation) OtherID(me uuid.UUID) uuid.UUID {
	if r.ProposerID == me {
		return r.TargetID
	}
	return r.ProposerID
}

// OtherTag is the other alliance's tag.
func (r Relation) OtherTag(me uuid.UUID) string {
	if r.ProposerID == me {
		return r.TargetTag
	}
	return r.ProposerTag
}

// NewsEntry is one line of the alliance's events (news.tpl).
type NewsEntry struct {
	Tick  int64
	Text  string     // the line as plain text
	Parts []NewsPart // the line in pieces, its players and alliances marked
}

// NewsPart is a piece of a news line: text, or the name of a player or an
// alliance (PlayerID / AllianceID set) that the page links.
type NewsPart struct {
	Text       string
	PlayerID   uuid.UUID
	AllianceID uuid.UUID
}

// Alliance is one alliance in full.
type Alliance struct {
	AllianceID  uuid.UUID
	WorldID     uuid.UUID
	Name        string
	Tag         string
	Description string
	Notice      string
	LeaderID    uuid.UUID
	Disbanded   bool
	Members     []Member // by population, the legacy order of getAllMember
	Invitations []Invitation
	Diplomacy   []Relation
	News        []NewsEntry // newest first
	MaxMembers  int         // the leader's Embassy capacity (Automation::updateMax)
	Points      int         // the members' population
	Rank        int         // among the world's alliances by points, 1-based
}

// Member returns the member, if any.
func (a *Alliance) Member(id uuid.UUID) (Member, bool) {
	for _, m := range a.Members {
		if m.PlayerID == id {
			return m, true
		}
	}
	return Member{}, false
}

// OwnOffers, ForeignOffers and Existing split the diplomacy as
// chgdiplo.tpl's three tables do.
func (a *Alliance) OwnOffers() []Relation {
	return a.filter(func(r Relation) bool { return r.Status == support.DiplomacyOffered && r.ProposerID == a.AllianceID })
}

func (a *Alliance) ForeignOffers() []Relation {
	return a.filter(func(r Relation) bool { return r.Status == support.DiplomacyOffered && r.TargetID == a.AllianceID })
}

func (a *Alliance) Existing() []Relation {
	return a.filter(func(r Relation) bool { return r.Status == support.DiplomacyAccepted })
}

func (a *Alliance) filter(keep func(Relation) bool) []Relation {
	var out []Relation
	for _, r := range a.Diplomacy {
		if keep(r) {
			out = append(out, r)
		}
	}
	return out
}

// RelatedTo reports whether a live row exists with the other alliance
// (Database::diplomacyInviteCheck2).
func (a *Alliance) RelatedTo(other uuid.UUID) bool {
	for _, r := range a.Diplomacy {
		if r.ProposerID == other || r.TargetID == other {
			return true
		}
	}
	return false
}

// OffersMade and OffersReceived count the live rows of a kind the
// alliance proposed, respectively was offered
// (Database::diplomacyCheckLimits).
func (a *Alliance) OffersMade(kind support.DiplomacyType) int {
	return len(a.filter(func(r Relation) bool { return r.Type == kind && r.ProposerID == a.AllianceID }))
}

func (a *Alliance) OffersReceived(kind support.DiplomacyType) int {
	return len(a.filter(func(r Relation) bool { return r.Type == kind && r.TargetID == a.AllianceID }))
}

// Successor is the member with the most population other than id, who
// takes over when the leader is kicked (Database::getAllMember2).
func (a *Alliance) Successor(id uuid.UUID) uuid.UUID {
	for _, m := range a.Members {
		if m.PlayerID != id {
			return m.PlayerID
		}
	}
	return uuid.Nil
}

// LeaderCandidates are the members a leaving founder may hand over to:
// everyone else with an Embassy at the level the alliance's size asks
// (quitalli.tpl:43-49).
func (a *Alliance) LeaderCandidates(leaving uuid.UUID) []Member {
	need := support.MinEmbassyLevelForLeader(len(a.Members))
	var out []Member
	for _, m := range a.Members {
		if m.PlayerID != leaving && m.EmbassyLevel >= need {
			out = append(out, m)
		}
	}
	return out
}

// Query asks for one alliance by ID.
type Query struct {
	AllianceID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.AllianceID.String()) }

type ReadModel struct {
	Data *Alliance
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	a, ok := alliances[query.AllianceID]
	if !ok || a.name == "" {
		return nil, ErrAllianceNotFound
	}
	return &ReadModel{Data: build(query.AllianceID, a)}, nil
}

// ByTagQuery asks for a world's alliance by its tag
// (Database::getAllianceID).
type ByTagQuery struct {
	WorldID uuid.UUID
	Tag     string
}

func (q ByTagQuery) ID() []byte { return []byte(q.WorldID.String() + "/" + q.Tag) }

func HandleByTagQuery(ctx context.Context, query ByTagQuery) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	for id, a := range alliances {
		if a.worldID == query.WorldID && !a.disbanded && a.tag == query.Tag {
			return &ReadModel{Data: build(id, a)}, nil
		}
	}
	return nil, ErrAllianceNotFound
}

// Summary is one line of the alliance ranking (Templates/Alliance/alliance.tpl).
type Summary struct {
	AllianceID uuid.UUID
	Tag        string
	Name       string
	Members    int
	Points     int
	Average    int
	Rank       int
}

// ListQuery asks for a world's alliances by points.
type ListQuery struct {
	WorldID uuid.UUID
}

func (q ListQuery) ID() []byte { return []byte(q.WorldID.String()) }

type ListReadModel struct {
	Data  []Summary
	Count int
	Tags  map[string]bool // every tag in use, for uniqueness
	Names map[string]bool // every name in use
}

func HandleListQuery(ctx context.Context, query ListQuery) (*ListReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	rm := &ListReadModel{Tags: make(map[string]bool), Names: make(map[string]bool)}
	for _, s := range ranking(query.WorldID) {
		rm.Data = append(rm.Data, s)
		rm.Tags[s.Tag] = true
		rm.Names[s.Name] = true
	}
	rm.Count = len(rm.Data)
	return rm, nil
}

// PlayerInvitation is an invitation as the Embassy page lists it.
type PlayerInvitation struct {
	InvitationID uuid.UUID
	AllianceID   uuid.UUID
	Tag          string
	Name         string
}

// InvitationsQuery asks for a player's pending invitations
// (Database::getInvitation).
type InvitationsQuery struct {
	PlayerID uuid.UUID
}

func (q InvitationsQuery) ID() []byte { return []byte(q.PlayerID.String()) }

type InvitationsReadModel struct {
	Data []PlayerInvitation
}

func HandleInvitationsQuery(ctx context.Context, query InvitationsQuery) (*InvitationsReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	rm := &InvitationsReadModel{}
	for id, inv := range invitations {
		if inv.inviteeID != query.PlayerID {
			continue
		}
		a := alliances[inv.allianceID]
		rm.Data = append(rm.Data, PlayerInvitation{InvitationID: id, AllianceID: inv.allianceID, Tag: a.tag, Name: a.name})
	}
	sort.Slice(rm.Data, func(i, j int) bool { return rm.Data[i].Tag < rm.Data[j].Tag })
	return rm, nil
}

// PlayerQuery looks a player up by username within a world, for the
// invitation form (User::exists / Database::getUserArray).
type PlayerQuery struct {
	WorldID  uuid.UUID
	Username string
}

func (q PlayerQuery) ID() []byte { return []byte(q.WorldID.String() + "/" + q.Username) }

type PlayerReadModel struct {
	Found        bool
	PlayerID     uuid.UUID
	Username     string
	AllianceID   uuid.UUID
	AllianceTag  string
	EmbassyLevel int
}

func HandlePlayerQuery(ctx context.Context, query PlayerQuery) (*PlayerReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	for id, pl := range players {
		if pl.worldID == query.WorldID && pl.username == query.Username && query.Username != "" {
			rm := &PlayerReadModel{Found: true, PlayerID: id, Username: pl.username, AllianceID: pl.allianceID, EmbassyLevel: embassyLevel(id)}
			if a, ok := alliances[pl.allianceID]; ok {
				rm.AllianceTag = a.tag
			}
			return rm, nil
		}
	}
	return &PlayerReadModel{}, nil
}

// build assembles the full read model; the caller holds mu.
func build(id uuid.UUID, a *alliance) *Alliance {
	out := &Alliance{
		AllianceID:  id,
		WorldID:     a.worldID,
		Name:        a.name,
		Tag:         a.tag,
		Description: a.description,
		Notice:      a.notice,
		LeaderID:    a.leaderID,
		Disbanded:   a.disbanded,
		News:        append([]NewsEntry(nil), a.news...),
		MaxMembers:  support.AllianceCapacity(embassyLevel(a.leaderID)),
	}
	order := make(map[uuid.UUID]int)
	for pid, m := range a.members {
		pop, count := population(pid)
		out.Members = append(out.Members, Member{
			PlayerID:     pid,
			Username:     name(pid),
			Permissions:  m.permissions,
			Title:        m.title,
			IsLeader:     pid == a.leaderID,
			Population:   pop,
			Villages:     count,
			EmbassyLevel: embassyLevel(pid),
			JoinedTick:   m.joinedTick,
		})
		order[pid] = m.order
		out.Points += pop
	}
	sort.Slice(out.Members, func(i, j int) bool {
		if out.Members[i].Population != out.Members[j].Population {
			return out.Members[i].Population > out.Members[j].Population
		}
		return order[out.Members[i].PlayerID] > order[out.Members[j].PlayerID]
	})
	for iid, inv := range a.invitations {
		out.Invitations = append(out.Invitations, Invitation{InvitationID: iid, InviterID: inv.inviterID, InviteeID: inv.inviteeID, InviterName: name(inv.inviterID), InviteeName: name(inv.inviteeID), SentTick: inv.sentTick})
	}
	sort.Slice(out.Invitations, func(i, j int) bool { return out.Invitations[i].SentTick < out.Invitations[j].SentTick })
	for rid, r := range relations {
		if r.proposerID != id && r.targetID != id {
			continue
		}
		out.Diplomacy = append(out.Diplomacy, Relation{
			DiplomacyID: rid,
			ProposerID:  r.proposerID,
			TargetID:    r.targetID,
			ProposerTag: tag(r.proposerID),
			TargetTag:   tag(r.targetID),
			Type:        r.kind,
			Status:      r.status,
		})
	}
	sort.Slice(out.Diplomacy, func(i, j int) bool {
		return out.Diplomacy[i].DiplomacyID.String() < out.Diplomacy[j].DiplomacyID.String()
	})
	for _, s := range ranking(a.worldID) {
		if s.AllianceID == id {
			out.Rank = s.Rank
		}
	}
	return out
}

func tag(id uuid.UUID) string {
	if a, ok := alliances[id]; ok {
		return a.tag
	}
	return "?"
}

// ranking lists a world's live alliances by points; the caller holds mu.
func ranking(worldID uuid.UUID) []Summary {
	var out []Summary
	for id, a := range alliances {
		if a.worldID != worldID || a.disbanded || a.name == "" {
			continue
		}
		s := Summary{AllianceID: id, Tag: a.tag, Name: a.name, Members: len(a.members)}
		for pid := range a.members {
			pop, _ := population(pid)
			s.Points += pop
		}
		if s.Members > 0 {
			s.Average = s.Points / s.Members
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Points != out[j].Points {
			return out[i].Points > out[j].Points
		}
		return out[i].Tag < out[j].Tag
	})
	for i := range out {
		out[i].Rank = i + 1
	}
	return out
}
