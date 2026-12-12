package activate_plus

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrUnknownFeature   = errors.New("unknown Plus feature")
	ErrInsufficientGold = errors.New("too little gold")
)

var _ cqrs.Command = (*Command)(nil)

// Command activates, or extends, one Plus feature for the player.
//
// Gold is the player's balance from the gold_balance read model,
// side-loaded: the player's stream does not see the gold spent on village
// streams. A feature runs for its real duration whatever the world's speed
// (8.tpl:10-12 adds PLUS_TIME unscaled), so no speed is needed.
type Command struct {
	WorldID     uuid.UUID
	PlayerID    uuid.UUID
	Feature     support.PlusFeature
	Gold        int
	CurrentTick int64
}

func (c Command) CommandType() string { return "activate_plus.Command" }

func (c Command) AggregateID() string { return c.PlayerID.String() }

type state struct {
	until map[support.PlusFeature]int64 // feature → tick it runs until
}

func initialState() state {
	return state{until: make(map[support.PlusFeature]int64)}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.PlusAccountActivated:
		feature := event.Feature
		if feature == "" {
			feature = support.PlusAccount
		}
		s.until[feature] = event.ExpiresTick
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	feature, ok := support.PlusFeatureOf(string(cmd.Feature))
	if !ok {
		return nil, ErrUnknownFeature
	}
	price := feature.Price()
	if cmd.Gold < price {
		return nil, ErrInsufficientGold
	}
	// A running feature is extended from its end, an expired one starts
	// now (8.tpl:9-13, 9.tpl:9-13).
	from := cmd.CurrentTick
	if until := s.until[feature]; until > from {
		from = until
	}
	expires := from + support.TicksFor(feature.Seconds(), 1)
	return []cqrs.Event{
		&events.PlusAccountActivated{
			WorldID:       cmd.WorldID,
			PlayerID:      cmd.PlayerID,
			Feature:       feature,
			ActivatedTick: cmd.CurrentTick,
			ExpiresTick:   expires,
			GoldSpent:     price,
		},
		&events.GoldSpent{
			WorldID:  cmd.WorldID,
			PlayerID: cmd.PlayerID,
			Amount:   price,
			Purpose:  feature.Name(),
			Tick:     cmd.CurrentTick,
		},
	}, nil
}

// NewCommandHandler handles the command on the player's stream, which may
// not exist yet (a player who never bought gold is refused for want of
// it, not for want of a stream).
func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide)
}
