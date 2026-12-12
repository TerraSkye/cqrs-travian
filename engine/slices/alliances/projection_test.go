package alliances

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func handle(t *testing.T, evts ...cqrs.Event) {
	t.Helper()
	handler := NewProjector()
	for _, e := range evts {
		if err := handler.Handle(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAllianceReadModel(t *testing.T) {
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	world, legion, horde := uuid.New(), uuid.New(), uuid.New()
	leader, big, small, stranger := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	leaderVillage, bigVillage, bigSecond := uuid.New(), uuid.New(), uuid.New()
	invitation, offer := uuid.New(), uuid.New()
	handle(t,
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: leader, Username: "leader"},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: big, Username: "big"},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: small, Username: "small"},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: stranger, Username: "stranger"},
		&events.VillageCreated{WorldID: world, VillageID: leaderVillage, PlayerID: leader},
		&events.VillageCreated{WorldID: world, VillageID: bigVillage, PlayerID: big},
		&events.VillageCreated{WorldID: world, VillageID: bigSecond, PlayerID: big},
		&events.BuildingCompleted{WorldID: world, VillageID: leaderVillage, BuildingType: support.Embassy, Slot: 20, NewLevel: 4},
		&events.BuildingCompleted{WorldID: world, VillageID: bigVillage, BuildingType: support.MainBuilding, Slot: 19, NewLevel: 5},
		&events.BuildingCompleted{WorldID: world, VillageID: bigSecond, BuildingType: support.Embassy, Slot: 21, NewLevel: 1},
		&events.AllianceCreated{WorldID: world, AllianceID: legion, FounderID: leader, Name: "Legion", Tag: "LEG", Tick: 1},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: legion, PlayerID: leader, Permissions: support.AllPermissions, Title: support.FounderTitle, Tick: 1},
		&events.AllianceInvitationSent{WorldID: world, AllianceID: legion, InvitationID: invitation, InviterID: leader, InviteeID: stranger, SentTick: 2},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: legion, PlayerID: big, Tick: 3},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: legion, PlayerID: small, Tick: 4},
		&events.AllianceRoleChanged{WorldID: world, AllianceID: legion, PlayerID: big, ChangedBy: leader, NewPermissions: support.PermDiplomacy, NewTitle: "Diplomat", Tick: 5},
		&events.AllianceCreated{WorldID: world, AllianceID: horde, FounderID: uuid.New(), Name: "Horde", Tag: "HRD", Tick: 6},
		&events.AllianceDiplomacyChanged{WorldID: world, AllianceID: horde, TargetAllianceID: legion, NewRelation: support.DiplomacyNAP, DiplomacyID: offer, ProposerAllianceID: horde, Status: support.DiplomacyOffered, Tick: 7},
	)

	rm, err := HandleQuery(t.Context(), Query{AllianceID: legion})
	if err != nil {
		t.Fatal(err)
	}
	a := rm.Data
	if a.Tag != "LEG" || a.LeaderID != leader || len(a.Members) != 3 || a.Rank != 1 || a.MaxMembers != 12 {
		t.Fatalf("alliance = %+v", a)
	}
	// Members by population: big (Main Building 5 and an Embassy 1 over two villages) first.
	if a.Members[0].Username != "big" || a.Members[0].Villages != 2 || a.Members[0].Population != support.Population(support.MainBuilding, 5)+support.Population(support.Embassy, 1) || a.Members[0].Title != "Diplomat" || !a.Members[0].Permissions.Has(support.PermDiplomacy) {
		t.Errorf("first member = %+v", a.Members[0])
	}
	if a.Points != a.Members[0].Population+a.Members[1].Population+a.Members[2].Population {
		t.Errorf("points = %d", a.Points)
	}
	if m, _ := a.Member(leader); !m.IsLeader || m.EmbassyLevel != 4 {
		t.Errorf("leader = %+v", m)
	}
	if len(a.Invitations) != 1 || a.Invitations[0].InviteeName != "stranger" || a.Invitations[0].InviterName != "leader" {
		t.Errorf("invitations = %+v", a.Invitations)
	}
	if fo := a.ForeignOffers(); len(fo) != 1 || fo[0].ProposerTag != "HRD" || fo[0].Type != support.DiplomacyNAP || len(a.OwnOffers()) != 0 || len(a.Existing()) != 0 {
		t.Errorf("diplomacy = %+v", a.Diplomacy)
	}
	if !a.RelatedTo(horde) || a.OffersReceived(support.DiplomacyNAP) != 1 || a.OffersMade(support.DiplomacyNAP) != 0 {
		t.Errorf("relations: %+v", a.Diplomacy)
	}
	if a.Successor(leader) != big {
		t.Errorf("successor = %v", a.Successor(leader))
	}
	if c := a.LeaderCandidates(leader); len(c) != 0 { // big has Embassy 1, small none; three members need level 3
		t.Errorf("candidates = %+v", c)
	}
	if a.News[0].Text != "Horde offered non-aggression pact to Legion." || a.News[len(a.News)-1].Text != "The alliance has been founded by leader." {
		t.Errorf("news = %+v", a.News)
	}

	// The invitee sees the invitation; the Embassy page needs it.
	inv, err := HandleInvitationsQuery(t.Context(), InvitationsQuery{PlayerID: stranger})
	if err != nil || len(inv.Data) != 1 || inv.Data[0].Tag != "LEG" || inv.Data[0].InvitationID != invitation {
		t.Errorf("invitations = %+v, %v", inv, err)
	}
	// Lookups by tag and by username.
	if byTag, err := HandleByTagQuery(t.Context(), ByTagQuery{WorldID: world, Tag: "HRD"}); err != nil || byTag.Data.AllianceID != horde || byTag.Data.Rank != 2 {
		t.Errorf("by tag = %+v, %v", byTag, err)
	}
	if _, err := HandleByTagQuery(t.Context(), ByTagQuery{WorldID: world, Tag: "XXX"}); err != ErrAllianceNotFound {
		t.Errorf("unknown tag: %v", err)
	}
	if pl, err := HandlePlayerQuery(t.Context(), PlayerQuery{WorldID: world, Username: "big"}); err != nil || !pl.Found || pl.PlayerID != big || pl.AllianceID != legion || pl.AllianceTag != "LEG" || pl.EmbassyLevel != 1 {
		t.Errorf("player = %+v, %v", pl, err)
	}
	if pl, _ := HandlePlayerQuery(t.Context(), PlayerQuery{WorldID: world, Username: "nobody"}); pl.Found {
		t.Errorf("unknown player found: %+v", pl)
	}
	list, err := HandleListQuery(t.Context(), ListQuery{WorldID: world})
	if err != nil || list.Count != 2 || list.Data[0].Tag != "LEG" || list.Data[0].Members != 3 || !list.Tags["HRD"] || !list.Names["Legion"] {
		t.Errorf("list = %+v, %v", list, err)
	}

	// The offer accepted, the leader handing over, a kick, the last one leaving.
	handle(t,
		&events.AllianceDiplomacyChanged{WorldID: world, AllianceID: legion, TargetAllianceID: horde, NewRelation: support.DiplomacyNAP, DiplomacyID: offer, ProposerAllianceID: horde, Status: support.DiplomacyAccepted, Tick: 8},
		&events.AllianceInvitationDeclined{WorldID: world, AllianceID: legion, InvitationID: invitation, PlayerID: stranger, DeclinedByID: stranger, Tick: 9},
		&events.AllianceMemberLeft{WorldID: world, AllianceID: legion, PlayerID: leader, NewLeaderID: big, Tick: 10},
		&events.AllianceMemberKicked{WorldID: world, AllianceID: legion, PlayerID: small, KickedByID: big, Tick: 11},
	)
	rm, _ = HandleQuery(t.Context(), Query{AllianceID: legion})
	a = rm.Data
	if a.LeaderID != big || len(a.Members) != 1 || a.Members[0].Title != support.LeaderTitle || a.Members[0].Permissions != support.AllPermissions || a.MaxMembers != 0 {
		t.Errorf("after handover = %+v", a)
	}
	if ex := a.Existing(); len(ex) != 1 || ex[0].OtherTag(legion) != "HRD" || len(a.ForeignOffers()) != 0 || len(a.Invitations) != 0 {
		t.Errorf("after acceptance = %+v", a.Diplomacy)
	}
	if inv, _ := HandleInvitationsQuery(t.Context(), InvitationsQuery{PlayerID: stranger}); len(inv.Data) != 0 {
		t.Errorf("declined invitation still listed: %+v", inv.Data)
	}
	if pl, _ := HandlePlayerQuery(t.Context(), PlayerQuery{WorldID: world, Username: "leader"}); pl.AllianceID != uuid.Nil {
		t.Errorf("former leader still a member: %+v", pl)
	}
	handle(t,
		&events.AllianceMemberLeft{WorldID: world, AllianceID: legion, PlayerID: big, Tick: 12},
		&events.AllianceDisbanded{WorldID: world, AllianceID: legion, LastMemberID: big, Tick: 12},
	)
	if list, _ := HandleListQuery(t.Context(), ListQuery{WorldID: world}); list.Count != 1 || list.Data[0].Tag != "HRD" || list.Data[0].Rank != 1 {
		t.Errorf("after disbanding = %+v", list)
	}
	if h, _ := HandleQuery(t.Context(), Query{AllianceID: horde}); len(h.Data.Diplomacy) != 0 {
		t.Errorf("relation survived the disbanding: %+v", h.Data.Diplomacy)
	}
	handle(t, &events.WorldEnded{WorldID: world})
	if _, err := HandleQuery(t.Context(), Query{AllianceID: horde}); err != ErrAllianceNotFound {
		t.Errorf("after the world ended: %v", err)
	}
}
