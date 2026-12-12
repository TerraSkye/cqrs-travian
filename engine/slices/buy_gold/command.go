package buy_gold

import (
	"context"
	"cqrs-travian/engine/events"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrInvalidAmount      = errors.New("the amount of gold must be positive")
	ErrMissingTransaction = errors.New("a purchase needs a transaction id")
)

var _ cqrs.Command = (*Command)(nil)

// Command credits Amount gold to the player, as the verified result of a
// purchase outside the game (TransactionID identifies it) or as a debug
// grant.
type Command struct {
	WorldID       uuid.UUID
	PlayerID      uuid.UUID
	Amount        int
	TransactionID string
	Package       string // the shop package bought, if any
	CurrentTick   int64
}

func (c Command) CommandType() string { return "buy_gold.Command" }

func (c Command) AggregateID() string { return c.PlayerID.String() }

type state struct {
	transactions map[string]bool
}

func initialState() state {
	return state{transactions: make(map[string]bool)}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.GoldPurchased:
		s.transactions[event.TransactionID] = true
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if cmd.Amount <= 0 {
		return nil, ErrInvalidAmount
	}
	if cmd.TransactionID == "" {
		return nil, ErrMissingTransaction
	}
	// A purchase credited once is not credited again.
	if s.transactions[cmd.TransactionID] {
		return nil, nil
	}
	return []cqrs.Event{
		&events.GoldPurchased{
			WorldID:       cmd.WorldID,
			PlayerID:      cmd.PlayerID,
			Amount:        cmd.Amount,
			TransactionID: cmd.TransactionID,
			Package:       cmd.Package,
			Tick:          cmd.CurrentTick,
		},
	}, nil
}

// NewCommandHandler handles the command on the player's stream, which the
// first purchase creates.
func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide)
}
