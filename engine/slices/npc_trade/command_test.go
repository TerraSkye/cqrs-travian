package npc_trade

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var world, village, player, other = uuid.New(), uuid.New(), uuid.New(), uuid.New()

func apply(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func completed(slot int, t support.BuildingType, level int) *events.BuildingCompleted {
	return &events.BuildingCompleted{WorldID: world, VillageID: village, QueueID: uuid.New(), BuildingType: t, Slot: slot, NewLevel: level}
}

// market is a village with a Marketplace, a level 1 Warehouse and Granary
// (1200 each) and 750 of everything; its fields (4-4-4-6 at level 0) grow
// more crop than the buildings eat, so the stock holds for a while.
func market() []cqrs.Event {
	return []cqrs.Event{
		&events.VillageCreated{WorldID: world, VillageID: village, PlayerID: player, ResourceFieldLayout: support.ResourceFieldLayout(3)},
		completed(20, support.Marketplace, 1),
		completed(21, support.Warehouse, 1),
		completed(22, support.Granary, 1),
	}
}

func TestTheStockIsCappedAtTheStorageLikeTheReadModel(t *testing.T) {
	// 750 + 1000 of everything, capped at the level 1 Warehouse/Granary
	// (1200): a trade over the capped total is what the page offers.
	s := apply(append(market(), &events.ResourcesReceived{WorldID: world, VillageID: village, Amount: support.Resources{1000, 1000, 1000, 1000}})...)
	if s.village.Balance != (support.Resources{1200, 1200, 1200, 1200}) {
		t.Fatalf("stock = %v", s.village.Balance)
	}
	cmd := Command{WorldID: world, VillageID: village, PlayerID: player, Resources: support.Resources{1200, 1200, 1100, 1300}, Gold: 3}
	if _, err := decide(s, cmd); err != ErrExceedsStorage {
		t.Errorf("over the Granary: %v", err)
	}
	cmd.Resources = support.Resources{1190, 1200, 1200, 1210}
	if _, err := decide(s, cmd); err != ErrExceedsStorage {
		t.Errorf("crop over the cap: %v", err)
	}
	s = apply(append(market(), &events.ResourcesReceived{WorldID: world, VillageID: village, Amount: support.Resources{1000, 1000, 1000, 1000}}, &events.ResourcesConsumed{WorldID: world, VillageID: village, Amount: support.Resources{100, 0, 0, 0}})...)
	cmd.Resources = support.Resources{1200, 1100, 1200, 1200}
	if evts, err := decide(s, cmd); err != nil || len(evts) == 0 {
		t.Errorf("a trade within the capped total: %v", err)
	}
}

func TestNPCTrade(t *testing.T) {
	cmd := func(res support.Resources, gold int) Command {
		return Command{WorldID: world, VillageID: village, PlayerID: player, Resources: res, Gold: gold, CurrentTick: 42}
	}
	tests := []struct {
		name   string
		events []cqrs.Event
		cmd    Command
		err    error
	}{
		{"redistribute", market(), cmd(support.Resources{1200, 600, 600, 600}, 3), nil},
		{"all into crop up to the granary", market(), cmd(support.Resources{900, 900, 0, 1200}, 10), nil},
		{"no village", nil, cmd(support.Resources{750, 750, 750, 750}, 3), ErrVillageNotFound},
		{"other player", market(), Command{WorldID: world, VillageID: village, PlayerID: other, Resources: support.Resources{750, 750, 750, 750}, Gold: 3}, ErrNotVillageOwner},
		{"no marketplace", []cqrs.Event{&events.VillageCreated{WorldID: world, VillageID: village, PlayerID: player}}, cmd(support.Resources{750, 750, 750, 750}, 3), ErrNoMarketplace},
		{"too little gold", market(), cmd(support.Resources{750, 750, 750, 750}, 2), ErrInsufficientGold},
		{"negative", market(), cmd(support.Resources{3750, -750, 0, 0}, 3), ErrNegativeAmount},
		{"more than the stock", market(), cmd(support.Resources{1000, 1000, 1000, 1000}, 3), ErrTotalChanged},
		{"less than the stock (what grew since the page goes)", market(), cmd(support.Resources{700, 700, 700, 700}, 3), nil},
		{"over the warehouse", market(), cmd(support.Resources{1201, 599, 600, 600}, 3), ErrExceedsStorage},
		{"over the granary", market(), cmd(support.Resources{600, 600, 599, 1201}, 3), ErrExceedsStorage},
		{"base storage without a warehouse", []cqrs.Event{&events.VillageCreated{WorldID: world, VillageID: village, PlayerID: player, ResourceFieldLayout: support.ResourceFieldLayout(3)}, completed(20, support.Marketplace, 1)}, cmd(support.Resources{801, 733, 733, 733}, 3), ErrExceedsStorage},
		{"world wonder village", append(market(), completed(30, support.WonderOfTheWorld, 1)), cmd(support.Resources{750, 750, 750, 750}, 3), ErrWorldWonder},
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
			if len(evts) != 4 {
				t.Fatalf("events = %v", evts)
			}
			trade := evts[0].(*events.NPCTradeCompleted)
			if trade.OldResources != (support.Resources{750, 750, 750, 750}) || trade.NewResources != tt.cmd.Resources || trade.GoldSpent != 3 || trade.Tick != 42 {
				t.Errorf("trade = %+v", trade)
			}
			consumed := evts[1].(*events.ResourcesConsumed)
			received := evts[2].(*events.ResourcesReceived)
			if consumed.Amount != trade.OldResources || received.Amount != trade.NewResources || consumed.Tick != 42 || received.Tick != 42 {
				t.Errorf("balance change = %+v, %+v", consumed, received)
			}
			spent := evts[3].(*events.GoldSpent)
			if spent.Amount != 3 || spent.PlayerID != player || spent.VillageID != village || spent.Tick != 42 {
				t.Errorf("spent = %+v", spent)
			}
			// The stream's stock is the new one afterwards.
			after := apply(append(tt.events, evts...)...)
			if after.village.Balance != tt.cmd.Resources {
				t.Errorf("stock after the trade = %v, want %v", after.village.Balance, tt.cmd.Resources)
			}
		})
	}
}

// The stock the trade must add up to is the one at the command's tick,
// as the page summed it: what the fields grew since the last event counts.
func TestTheTotalIsTheStockAtTheCommandTick(t *testing.T) {
	s := apply(market()...)
	stock := s.village.Stock(3600)
	if stock[0] != 758 { // 750 + 8 wood an hour
		t.Fatalf("stock after an hour = %v", stock)
	}
	cmd := Command{WorldID: world, VillageID: village, PlayerID: player, Resources: stock, Gold: 3, CurrentTick: 3600}
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("the stock after an hour: %v", err)
	}
	if trade := evts[0].(*events.NPCTradeCompleted); trade.OldResources != stock {
		t.Errorf("OldResources = %v, want %v", trade.OldResources, stock)
	}
	cmd.CurrentTick = 0
	if _, err := decide(s, cmd); err != ErrTotalChanged {
		t.Errorf("the same total at tick 0: %v", err)
	}
}
