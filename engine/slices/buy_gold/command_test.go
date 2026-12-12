package buy_gold

import (
	"cqrs-travian/engine/events"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var world, player = uuid.New(), uuid.New()

func apply(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func TestBuyGold(t *testing.T) {
	tests := []struct {
		name   string
		events []cqrs.Event
		cmd    Command
		err    error
		want   int // events emitted
	}{
		{"first purchase", nil, Command{WorldID: world, PlayerID: player, Amount: 60, TransactionID: "t1", Package: "Package A", CurrentTick: 5}, nil, 1},
		{"zero gold", nil, Command{WorldID: world, PlayerID: player, Amount: 0, TransactionID: "t1"}, ErrInvalidAmount, 0},
		{"negative gold", nil, Command{WorldID: world, PlayerID: player, Amount: -5, TransactionID: "t1"}, ErrInvalidAmount, 0},
		{"no transaction", nil, Command{WorldID: world, PlayerID: player, Amount: 60}, ErrMissingTransaction, 0},
		{"same transaction again", []cqrs.Event{&events.GoldPurchased{WorldID: world, PlayerID: player, Amount: 60, TransactionID: "t1"}}, Command{WorldID: world, PlayerID: player, Amount: 60, TransactionID: "t1"}, nil, 0},
		{"another transaction", []cqrs.Event{&events.GoldPurchased{WorldID: world, PlayerID: player, Amount: 60, TransactionID: "t1"}}, Command{WorldID: world, PlayerID: player, Amount: 120, TransactionID: "t2"}, nil, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			evts, err := decide(apply(tt.events...), tt.cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if len(evts) != tt.want {
				t.Fatalf("events = %v, want %d", evts, tt.want)
			}
			if tt.want == 1 {
				got := evts[0].(*events.GoldPurchased)
				if got.Amount != tt.cmd.Amount || got.TransactionID != tt.cmd.TransactionID || got.Package != tt.cmd.Package || got.Tick != tt.cmd.CurrentTick || got.PlayerID != player {
					t.Errorf("purchased = %+v", got)
				}
			}
		})
	}
}
