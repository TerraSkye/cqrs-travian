package change_diplomacy

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/alliances/aggregate"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var world, us, them, third, diplomat, member = uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()

func state(extra ...cqrs.Event) aggregate.State {
	s := aggregate.Initial()
	for _, e := range append([]cqrs.Event{
		&events.AllianceCreated{WorldID: world, AllianceID: us, FounderID: diplomat},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: us, PlayerID: diplomat, Permissions: support.AllPermissions},
		&events.AllianceMemberJoined{WorldID: world, AllianceID: us, PlayerID: member},
	}, extra...) {
		s = aggregate.Evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func TestOffer(t *testing.T) {
	ok := OfferCommand{WorldID: world, AllianceID: us, PlayerID: diplomat, DiplomacyID: uuid.New(), TargetTag: "THEM", TargetAllianceID: them, Type: support.DiplomacyNAP, CurrentTick: 8}
	ownOffer := &events.AllianceDiplomacyChanged{WorldID: world, AllianceID: us, TargetAllianceID: them, NewRelation: support.DiplomacyAlly, DiplomacyID: uuid.New(), ProposerAllianceID: us, Status: support.DiplomacyOffered}
	tests := []struct {
		name  string
		extra []cqrs.Event
		mod   func(c *OfferCommand)
		err   error
	}{
		{"offered", nil, func(c *OfferCommand) {}, nil},
		{"war ignores the limits", nil, func(c *OfferCommand) { c.Type = support.DiplomacyWar; c.OffersMade = 3 }, nil},
		{"without permission", nil, func(c *OfferCommand) { c.PlayerID = member }, ErrNoPermission},
		{"no tag", nil, func(c *OfferCommand) { c.TargetTag = "" }, ErrEmpty},
		{"no kind", nil, func(c *OfferCommand) { c.Type = "" }, ErrEmpty},
		{"unknown alliance", nil, func(c *OfferCommand) { c.TargetAllianceID = uuid.Nil }, ErrNoSuchAlliance},
		{"own alliance", nil, func(c *OfferCommand) { c.TargetAllianceID = us }, ErrOwnAlliance},
		{"wrong kind", nil, func(c *OfferCommand) { c.Type = "friends" }, ErrWrongType},
		{"already related (side-loaded)", nil, func(c *OfferCommand) { c.AlreadyRelated = true }, ErrAlreadyRelated},
		{"already related (own stream)", []cqrs.Event{ownOffer}, func(c *OfferCommand) {}, ErrAlreadyRelated},
		{"too many made", nil, func(c *OfferCommand) { c.OffersMade = 3 }, ErrTooManyPacts},
		{"too many received", nil, func(c *OfferCommand) { c.OffersReceived = 3 }, ErrTooManyPacts},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := ok
			tt.mod(&cmd)
			evts, err := decideOffer(state(tt.extra...), cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err != nil {
				return
			}
			offered := evts[0].(*events.AllianceDiplomacyChanged)
			if offered.Status != support.DiplomacyOffered || offered.ProposerAllianceID != us || offered.TargetAllianceID != them || offered.NewRelation != cmd.Type {
				t.Errorf("offered = %+v", offered)
			}
			s := aggregate.Evolve(state(), &cqrs.Envelope{Event: offered})
			if !s.RelatedTo(them) || s.RelatedTo(third) {
				t.Errorf("state = %+v", s.Diplomacy)
			}
		})
	}
}

func TestRespondAndCancel(t *testing.T) {
	id := uuid.New()
	s := state()
	if _, err := decideRespond(s, RespondCommand{WorldID: world, AllianceID: us, PlayerID: member, DiplomacyID: id, ProposerAllianceID: them, Type: support.DiplomacyAlly, Accept: true}); err != ErrNoPermission {
		t.Errorf("without permission: %v", err)
	}
	if _, err := decideRespond(s, RespondCommand{WorldID: world, AllianceID: us, PlayerID: diplomat, DiplomacyID: id, Type: support.DiplomacyAlly, Accept: true}); err != ErrOfferUnknown {
		t.Errorf("without proposer: %v", err)
	}
	evts, err := decideRespond(s, RespondCommand{WorldID: world, AllianceID: us, PlayerID: diplomat, DiplomacyID: id, ProposerAllianceID: them, Type: support.DiplomacyAlly, Accept: true, CurrentTick: 9})
	if err != nil {
		t.Fatal(err)
	}
	accepted := evts[0].(*events.AllianceDiplomacyChanged)
	if accepted.Status != support.DiplomacyAccepted || accepted.NewRelation != support.DiplomacyAlly || accepted.ProposerAllianceID != them || accepted.TargetAllianceID != them {
		t.Errorf("accepted = %+v", accepted)
	}
	s = aggregate.Evolve(s, &cqrs.Envelope{Event: accepted})
	if d := s.Diplomacy[id]; d.ProposerID != them || d.TargetID != us || d.Status != support.DiplomacyAccepted {
		t.Errorf("row = %+v", d)
	}
	if _, err := decideRespond(s, RespondCommand{WorldID: world, AllianceID: us, PlayerID: diplomat, DiplomacyID: id, ProposerAllianceID: them, Type: support.DiplomacyAlly}); err != ErrOfferUnknown {
		t.Errorf("answered twice: %v", err)
	}
	// A declined offer leaves no relation.
	declined, err := decideRespond(state(), RespondCommand{WorldID: world, AllianceID: us, PlayerID: diplomat, DiplomacyID: uuid.New(), ProposerAllianceID: them, Type: support.DiplomacyNAP})
	if err != nil || declined[0].(*events.AllianceDiplomacyChanged).Status != support.DiplomacyDeclined || declined[0].(*events.AllianceDiplomacyChanged).NewRelation != support.DiplomacyNeutral {
		t.Errorf("declined = %+v, %v", declined, err)
	}

	// Ending the accepted relationship from the target's side.
	ended, err := decideCancel(s, CancelCommand{WorldID: world, AllianceID: us, PlayerID: diplomat, DiplomacyID: id, CurrentTick: 10})
	if err != nil {
		t.Fatal(err)
	}
	e := ended[0].(*events.AllianceDiplomacyChanged)
	if e.Status != support.DiplomacyEnded || e.TargetAllianceID != them || e.OldRelation != support.DiplomacyAlly || e.NewRelation != support.DiplomacyNeutral {
		t.Errorf("ended = %+v", e)
	}
	s = aggregate.Evolve(s, &cqrs.Envelope{Event: e})
	if s.RelatedTo(them) {
		t.Error("still related")
	}
	if _, err := decideCancel(s, CancelCommand{WorldID: world, AllianceID: us, PlayerID: diplomat, DiplomacyID: id}); err != ErrRelationUnknown {
		t.Errorf("ended twice: %v", err)
	}

	// Withdrawing an own offer.
	offerID := uuid.New()
	s = state(&events.AllianceDiplomacyChanged{WorldID: world, AllianceID: us, TargetAllianceID: them, NewRelation: support.DiplomacyNAP, DiplomacyID: offerID, ProposerAllianceID: us, Status: support.DiplomacyOffered})
	cancelled, err := decideCancel(s, CancelCommand{WorldID: world, AllianceID: us, PlayerID: diplomat, DiplomacyID: offerID})
	if err != nil || cancelled[0].(*events.AllianceDiplomacyChanged).Status != support.DiplomacyCancelled || cancelled[0].(*events.AllianceDiplomacyChanged).TargetAllianceID != them {
		t.Errorf("cancelled = %+v, %v", cancelled, err)
	}
	if _, err := decideCancel(s, CancelCommand{WorldID: world, AllianceID: us, PlayerID: diplomat, DiplomacyID: uuid.New()}); err != ErrRelationUnknown {
		t.Errorf("unknown row: %v", err)
	}
}
