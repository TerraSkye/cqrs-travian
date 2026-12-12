package activate_plus

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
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

func TestActivatePlus(t *testing.T) {
	week := int64(7 * 86400)
	tests := []struct {
		name    string
		events  []cqrs.Event
		cmd     Command
		err     error
		expires int64
		price   int
	}{
		{"plus account", nil, Command{WorldID: world, PlayerID: player, Feature: support.PlusAccount, Gold: 10, CurrentTick: 100}, nil, 100 + week, 10},
		{"wood bonus is not shortened by the world speed", nil, Command{WorldID: world, PlayerID: player, Feature: support.WoodBonus, Gold: 5, CurrentTick: 100}, nil, 100 + week, 5},
		{"crop bonus", nil, Command{WorldID: world, PlayerID: player, Feature: support.CropBonus, Gold: 7, CurrentTick: 0}, nil, week, 5},
		{"too little gold for plus", nil, Command{WorldID: world, PlayerID: player, Feature: support.PlusAccount, Gold: 9}, ErrInsufficientGold, 0, 0},
		{"too little gold for a bonus", nil, Command{WorldID: world, PlayerID: player, Feature: support.IronBonus, Gold: 4}, ErrInsufficientGold, 0, 0},
		{"unknown feature", nil, Command{WorldID: world, PlayerID: player, Feature: "goldclub", Gold: 100}, ErrUnknownFeature, 0, 0},
		{"extends a running plus from its end",
			[]cqrs.Event{&events.PlusAccountActivated{WorldID: world, PlayerID: player, Feature: support.PlusAccount, ActivatedTick: 50, ExpiresTick: 50 + week}},
			Command{WorldID: world, PlayerID: player, Feature: support.PlusAccount, Gold: 10, CurrentTick: 100}, nil, 50 + 2*week, 10},
		{"an expired bonus starts now",
			[]cqrs.Event{&events.PlusAccountActivated{WorldID: world, PlayerID: player, Feature: support.ClayBonus, ActivatedTick: 0, ExpiresTick: 10}},
			Command{WorldID: world, PlayerID: player, Feature: support.ClayBonus, Gold: 5, CurrentTick: 100}, nil, 100 + week, 5},
		{"an old event without feature is the plus account",
			[]cqrs.Event{&events.PlusAccountActivated{WorldID: world, PlayerID: player, ActivatedTick: 0, ExpiresTick: 500}},
			Command{WorldID: world, PlayerID: player, Feature: support.PlusAccount, Gold: 10, CurrentTick: 100}, nil, 500 + week, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			evts, err := decide(apply(tt.events...), tt.cmd)
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
			if err != nil {
				return
			}
			if len(evts) != 2 {
				t.Fatalf("events = %v", evts)
			}
			activated := evts[0].(*events.PlusAccountActivated)
			if activated.Feature != tt.cmd.Feature || activated.ActivatedTick != tt.cmd.CurrentTick || activated.ExpiresTick != tt.expires || activated.GoldSpent != tt.price {
				t.Errorf("activated = %+v, want expires %d for %d gold", activated, tt.expires, tt.price)
			}
			spent := evts[1].(*events.GoldSpent)
			if spent.Amount != tt.price || spent.PlayerID != player || spent.Tick != tt.cmd.CurrentTick || spent.Purpose != tt.cmd.Feature.Name() {
				t.Errorf("spent = %+v", spent)
			}
		})
	}
}
