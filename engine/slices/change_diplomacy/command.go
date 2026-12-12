package change_diplomacy

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/alliances/aggregate"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrNoPermission    = aggregate.ErrNoPermission
	ErrEmpty           = errors.New("name or diplomacy empty")                                                                                          // NAME_OR_DIPL_EMPTY (en.php:80)
	ErrNoSuchAlliance  = errors.New("alliance does not exist")                                                                                          // ALLY_DOESNT_EXISTS (en.php:81)
	ErrOwnAlliance     = errors.New("you cannot invite your own alliance")                                                                              // CANNOT_INVITE_SAME_ALLY (en.php:82)
	ErrWrongType       = errors.New("wrong choice made")                                                                                                // WRONG_DIPLOMACY (en.php:83)
	ErrAlreadyRelated  = errors.New("either you have already sent a pact to this alliance, they sent it to yours or you already have a pact with them") // INVITE_ALREADY_SENT (en.php:84)
	ErrTooManyPacts    = errors.New("either you cannot offer more pacts of this kind or this alliance has reached the limit for this kind of pacts")    // ALLY_TOO_MUCH_PACTS (en.php:89)
	ErrOfferUnknown    = errors.New("there is no such offer")
	ErrRelationUnknown = errors.New("there is no such relationship")
)

var _ cqrs.Command = (*OfferCommand)(nil)

// OfferCommand proposes a confederation, a non-aggression pact or
// declares war on another alliance (Alliance::changediplomacy).
// Side-loaded by the page from the alliances read model: TargetAllianceID
// for the tag entered (uuid.Nil when none), AlreadyRelated (any live row
// between the two in either direction, Database::diplomacyInviteCheck2),
// and OffersMade / OffersReceived: how many live rows of Type the
// alliance is the proposer, respectively the target, of
// (Database::diplomacyCheckLimits). DiplomacyID names the row on both
// streams; the caller generates it.
type OfferCommand struct {
	WorldID          uuid.UUID
	AllianceID       uuid.UUID
	PlayerID         uuid.UUID
	DiplomacyID      uuid.UUID
	TargetTag        string
	TargetAllianceID uuid.UUID
	Type             support.DiplomacyType
	AlreadyRelated   bool
	OffersMade       int
	OffersReceived   int
	CurrentTick      int64
}

func (c OfferCommand) CommandType() string { return "change_diplomacy.OfferCommand" }

func (c OfferCommand) AggregateID() string { return c.AllianceID.String() }

func decideOffer(s aggregate.State, cmd OfferCommand) ([]cqrs.Event, error) {
	if err := s.Alive(); err != nil {
		return nil, err
	}
	if err := s.Can(cmd.PlayerID, support.PermDiplomacy); err != nil {
		return nil, err
	}
	switch {
	case cmd.TargetTag == "" || cmd.Type == "":
		return nil, ErrEmpty
	case cmd.TargetAllianceID == uuid.Nil:
		return nil, ErrNoSuchAlliance
	case cmd.TargetAllianceID == cmd.AllianceID:
		return nil, ErrOwnAlliance
	case cmd.Type != support.DiplomacyAlly && cmd.Type != support.DiplomacyNAP && cmd.Type != support.DiplomacyWar:
		return nil, ErrWrongType
	case cmd.AlreadyRelated || s.RelatedTo(cmd.TargetAllianceID):
		return nil, ErrAlreadyRelated
	case cmd.Type != support.DiplomacyWar && (cmd.OffersMade >= support.DiplomacyLimit || cmd.OffersReceived >= support.DiplomacyLimit):
		return nil, ErrTooManyPacts
	}
	return []cqrs.Event{
		&events.AllianceDiplomacyChanged{
			WorldID:            cmd.WorldID,
			AllianceID:         cmd.AllianceID,
			TargetAllianceID:   cmd.TargetAllianceID,
			OldRelation:        support.DiplomacyNeutral,
			NewRelation:        cmd.Type,
			DiplomacyID:        cmd.DiplomacyID,
			ProposerAllianceID: cmd.AllianceID,
			Status:             support.DiplomacyOffered,
			ChangedBy:          cmd.PlayerID,
			Tick:               cmd.CurrentTick,
		},
	}, nil
}

func NewOfferCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd OfferCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, aggregate.Initial, aggregate.Evolve, decideOffer, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*RespondCommand)(nil)

// RespondCommand accepts (Accept true) or denies an offer another alliance
// made to this one (allianz.php:269-278, Database::diplomacyInviteAccept /
// diplomacyInviteDenied). The offer lives on the proposer's stream, so the
// page side-loads ProposerAllianceID and Type from the alliances read
// model, which has it.
type RespondCommand struct {
	WorldID            uuid.UUID
	AllianceID         uuid.UUID
	PlayerID           uuid.UUID
	DiplomacyID        uuid.UUID
	ProposerAllianceID uuid.UUID
	Type               support.DiplomacyType
	Accept             bool
	CurrentTick        int64
}

func (c RespondCommand) CommandType() string { return "change_diplomacy.RespondCommand" }

func (c RespondCommand) AggregateID() string { return c.AllianceID.String() }

func decideRespond(s aggregate.State, cmd RespondCommand) ([]cqrs.Event, error) {
	if err := s.Alive(); err != nil {
		return nil, err
	}
	if err := s.Can(cmd.PlayerID, support.PermDiplomacy); err != nil {
		return nil, err
	}
	if cmd.ProposerAllianceID == uuid.Nil || cmd.ProposerAllianceID == cmd.AllianceID || cmd.Type == "" {
		return nil, ErrOfferUnknown
	}
	if d, ok := s.Diplomacy[cmd.DiplomacyID]; ok && d.Status != support.DiplomacyOffered {
		return nil, ErrOfferUnknown // already answered
	}
	status, relation := support.DiplomacyDeclined, support.DiplomacyNeutral
	if cmd.Accept {
		status, relation = support.DiplomacyAccepted, cmd.Type
	}
	return []cqrs.Event{
		&events.AllianceDiplomacyChanged{
			WorldID:            cmd.WorldID,
			AllianceID:         cmd.AllianceID,
			TargetAllianceID:   cmd.ProposerAllianceID,
			OldRelation:        support.DiplomacyNeutral,
			NewRelation:        relation,
			DiplomacyID:        cmd.DiplomacyID,
			ProposerAllianceID: cmd.ProposerAllianceID,
			Status:             status,
			ChangedBy:          cmd.PlayerID,
			Tick:               cmd.CurrentTick,
		},
	}, nil
}

func NewRespondCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd RespondCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, aggregate.Initial, aggregate.Evolve, decideRespond, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*CancelCommand)(nil)

// CancelCommand withdraws an offer this alliance made (allianz.php:264-267,
// Database::diplomacyCancelOffer) or ends an accepted relationship from
// either side (allianz.php:279-282, Database::diplomacyCancelExistingRelationship).
// For a relationship this alliance accepted the row is on its own
// stream; for one it proposed, too. OtherAllianceID and Type are
// side-loaded so the read model can tell the other side.
type CancelCommand struct {
	WorldID         uuid.UUID
	AllianceID      uuid.UUID
	PlayerID        uuid.UUID
	DiplomacyID     uuid.UUID
	OtherAllianceID uuid.UUID
	Type            support.DiplomacyType
	CurrentTick     int64
}

func (c CancelCommand) CommandType() string { return "change_diplomacy.CancelCommand" }

func (c CancelCommand) AggregateID() string { return c.AllianceID.String() }

func decideCancel(s aggregate.State, cmd CancelCommand) ([]cqrs.Event, error) {
	if err := s.Alive(); err != nil {
		return nil, err
	}
	if err := s.Can(cmd.PlayerID, support.PermDiplomacy); err != nil {
		return nil, err
	}
	d, ok := s.Diplomacy[cmd.DiplomacyID]
	if !ok {
		return nil, ErrRelationUnknown
	}
	var status support.DiplomacyStatus
	switch {
	case d.Status == support.DiplomacyOffered && d.ProposerID == cmd.AllianceID:
		status = support.DiplomacyCancelled
	case d.Status == support.DiplomacyAccepted:
		status = support.DiplomacyEnded
	default:
		return nil, ErrRelationUnknown
	}
	other := cmd.OtherAllianceID
	if other == uuid.Nil {
		other = d.TargetID
		if d.ProposerID != cmd.AllianceID {
			other = d.ProposerID
		}
	}
	return []cqrs.Event{
		&events.AllianceDiplomacyChanged{
			WorldID:            cmd.WorldID,
			AllianceID:         cmd.AllianceID,
			TargetAllianceID:   other,
			OldRelation:        d.Type,
			NewRelation:        support.DiplomacyNeutral,
			DiplomacyID:        cmd.DiplomacyID,
			ProposerAllianceID: d.ProposerID,
			Status:             status,
			ChangedBy:          cmd.PlayerID,
			Tick:               cmd.CurrentTick,
		},
	}, nil
}

func NewCancelCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd CancelCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, aggregate.Initial, aggregate.Evolve, decideCancel, cqrs.WithStreamState(cqrs.StreamExists{}))
}
