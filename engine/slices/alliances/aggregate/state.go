// Package aggregate is the fold of an alliance's stream that the alliance
// command slices (create_alliance, invite_to_alliance, respond_to_invitation,
// leave_alliance, kick_member, change_member_role,
// update_alliance_description, change_diplomacy) decide on, as the village
// slices share economy.Village. One stream per alliance, keyed by
// AllianceID; facts about the other side of a diplomacy row, and about a
// player's membership elsewhere, are side-loaded by the caller from the
// alliances and player_alliance read models.
package aggregate

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// Errors shared by the alliance command slices, worded as the legacy
// GameEngine/Lang/en.php labels.
var (
	ErrAllianceNotFound  = errors.New("alliance does not exist")                        // ALLY_DOESNT_EXISTS (en.php:81)
	ErrAllianceDisbanded = errors.New("the alliance no longer exists")                  // Database::deleteAlliance
	ErrNotMember         = errors.New("this user is not in your alliance!")             // USER_NOT_IN_YOUR_ALLY (en.php:76)
	ErrNoPermission      = errors.New("you don't have enough permissions!")             // NO_PERMISSION (en.php:79)
	ErrAlreadyMember     = errors.New("you're already in an alliance")                  // ALREADY_ALLY_MEMBER (en.php:74)
	ErrInvitationUnknown = errors.New("there is no such invitation")                    // Alliance::acceptInvite finds no row
	ErrSelf              = errors.New("you can't edit your own permissions!")           // CANT_EDIT_YOUR_PERMISSIONS (en.php:77)
	ErrLeader            = errors.New("alliance leader's permissions can't be edited!") // CANT_EDIT_LEADER_PERMISSIONS (en.php:78)
)

// Member is a member's standing in the alliance.
type Member struct {
	Permissions support.AlliancePermissions
	Title       string
	JoinedTick  int64
}

// Invitation is a pending invitation.
type Invitation struct {
	InviteeID uuid.UUID
	InviterID uuid.UUID
	SentTick  int64
}

// Diplomacy is a diplomacy row as this alliance's stream knows it: the
// rows it proposed and the rows it answered. Rows proposed to it that it
// has not answered yet live only on the proposer's stream.
type Diplomacy struct {
	ProposerID uuid.UUID
	TargetID   uuid.UUID
	Type       support.DiplomacyType
	Status     support.DiplomacyStatus
}

// State is the alliance as its stream tells it.
type State struct {
	Exists      bool
	Disbanded   bool
	WorldID     uuid.UUID
	Name        string
	Tag         string
	Description string
	Notice      string
	LeaderID    uuid.UUID
	Members     map[uuid.UUID]Member
	Invitations map[uuid.UUID]Invitation // pending, by invitation ID
	Diplomacy   map[uuid.UUID]Diplomacy  // by diplomacy ID
}

// Initial is the state before the stream exists.
func Initial() State {
	return State{
		Members:     make(map[uuid.UUID]Member),
		Invitations: make(map[uuid.UUID]Invitation),
		Diplomacy:   make(map[uuid.UUID]Diplomacy),
	}
}

// Evolve applies one event of the alliance's stream.
func Evolve(s State, envelope *cqrs.Envelope) State {
	switch event := envelope.Event.(type) {
	case *events.AllianceCreated:
		s.Exists = true
		s.WorldID = event.WorldID
		s.Name = event.Name
		s.Tag = event.Tag
		s.Description = event.Description
		s.LeaderID = event.FounderID
	case *events.AllianceRenamed:
		s.Name = event.NewName
		s.Tag = event.NewTag
	case *events.AllianceDescriptionUpdated:
		s.Description = event.NewDescription
		s.Notice = event.NewNotice
	case *events.AllianceInvitationSent:
		s.Invitations[event.InvitationID] = Invitation{InviteeID: event.InviteeID, InviterID: event.InviterID, SentTick: event.SentTick}
	case *events.AllianceInvitationAccepted:
		delete(s.Invitations, event.InvitationID)
	case *events.AllianceInvitationDeclined:
		delete(s.Invitations, event.InvitationID)
	case *events.AllianceMemberJoined:
		s.Members[event.PlayerID] = Member{Permissions: event.Permissions, Title: event.Title, JoinedTick: event.Tick}
	case *events.AllianceRoleChanged:
		if m, ok := s.Members[event.PlayerID]; ok {
			m.Permissions = event.NewPermissions
			m.Title = event.NewTitle
			s.Members[event.PlayerID] = m
		}
	case *events.AllianceMemberLeft:
		delete(s.Members, event.PlayerID)
		s.promote(event.NewLeaderID, support.LeaderTitle)
	case *events.AllianceMemberKicked:
		delete(s.Members, event.PlayerID)
		s.promote(event.NewLeaderID, support.LeaderTitle)
	case *events.AllianceDiplomacyChanged:
		s.Diplomacy[event.DiplomacyID] = Diplomacy{
			ProposerID: event.ProposerAllianceID,
			TargetID:   other(event.ProposerAllianceID, event.AllianceID, event.TargetAllianceID),
			Type:       event.NewRelation,
			Status:     event.Status,
		}
	case *events.AllianceDisbanded:
		s.Disbanded = true
	}
	return s
}

// other returns whichever of a and b is not proposer.
func other(proposer, a, b uuid.UUID) uuid.UUID {
	if a == proposer {
		return b
	}
	return a
}

// promote makes id the leader with every permission, when set.
func (s *State) promote(id uuid.UUID, title string) {
	if id == uuid.Nil {
		return
	}
	if m, ok := s.Members[id]; ok {
		m.Permissions = support.AllPermissions
		m.Title = title
		s.Members[id] = m
	}
	s.LeaderID = id
}

// Alive reports the alliance exists and has not been disbanded.
func (s State) Alive() error {
	if !s.Exists {
		return ErrAllianceNotFound
	}
	if s.Disbanded {
		return ErrAllianceDisbanded
	}
	return nil
}

// Can reports whether player is a member with the permission.
func (s State) Can(player uuid.UUID, want support.AlliancePermissions) error {
	m, ok := s.Members[player]
	if !ok {
		return ErrNotMember
	}
	if !m.Permissions.Has(want) {
		return ErrNoPermission
	}
	return nil
}

// IsMember reports whether player belongs to the alliance.
func (s State) IsMember(player uuid.UUID) bool {
	_, ok := s.Members[player]
	return ok
}

// PendingInvitationFor returns the pending invitation of player, if any.
func (s State) PendingInvitationFor(player uuid.UUID) (uuid.UUID, bool) {
	for id, inv := range s.Invitations {
		if inv.InviteeID == player {
			return id, true
		}
	}
	return uuid.Nil, false
}

// RelatedTo reports whether this stream holds a live row (offered or
// accepted) with the other alliance.
func (s State) RelatedTo(allianceID uuid.UUID) bool {
	for _, d := range s.Diplomacy {
		if d.Status != support.DiplomacyOffered && d.Status != support.DiplomacyAccepted {
			continue
		}
		if d.ProposerID == allianceID || d.TargetID == allianceID {
			return true
		}
	}
	return false
}
