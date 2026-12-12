package npc_trade

import (
	"context"
	"cqrs-travian/engine/economy"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrVillageNotFound  = errors.New("village not found")
	ErrNotVillageOwner  = errors.New("player does not own this village")
	ErrNoMarketplace    = errors.New("the village has no Marketplace")
	ErrInsufficientGold = errors.New("too little gold")
	ErrNegativeAmount   = errors.New("resources cannot be negative")
	ErrTotalChanged     = errors.New("the resources add up to more than the current stock")
	ErrExceedsStorage   = errors.New("a resource would exceed the storage")
	ErrWorldWonder      = errors.New("a village with a Wonder of the World cannot trade with the NPC merchant")
)

var _ cqrs.Command = (*Command)(nil)

// Command redistributes the village's stock among the four resources at
// the NPC merchant. Gold is the player's balance from the gold_balance
// read model, side-loaded: the village's stream does not hold it; so is
// ProductionBonus, the player's Plus production bonus per resource in
// percent (village_overview folds plus_features in). The stock is settled
// up to CurrentTick, the same tick the page summed it at.
type Command struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	PlayerID        uuid.UUID
	Resources       support.Resources // the stock wanted
	Gold            int
	CurrentTick     int64
	ProductionBonus [4]int
}

func (c Command) CommandType() string { return "npc_trade.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	village       economy.Village // the stock, its storage and what produces it
	villageExists bool
	playerID      uuid.UUID
	slotTypes     map[int]support.BuildingType
	slotLevels    map[int]int
}

func initialState() state {
	return state{slotTypes: make(map[int]support.BuildingType), slotLevels: make(map[int]int)}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	s.village.Apply(envelope)
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.playerID = event.PlayerID
	case *events.BuildingCompleted:
		s.slotTypes[event.Slot] = event.BuildingType
		s.slotLevels[event.Slot] = event.NewLevel
	case *events.BuildingDemolished:
		s.lower(event.Slot, event.ToLevel)
	case *events.BuildingDestroyed:
		s.lower(event.Slot, event.ToLevel)
	}
	return s
}

func (s *state) lower(slot, level int) {
	s.slotLevels[slot] = level
	if level == 0 {
		delete(s.slotTypes, slot)
	}
}

func (s state) typeLevel(t support.BuildingType) int {
	level := 0
	for slot, st := range s.slotTypes {
		if st == t && s.slotLevels[slot] > level {
			level = s.slotLevels[slot]
		}
	}
	return level
}

func (s state) hasType(t support.BuildingType) bool {
	for _, st := range s.slotTypes {
		if st == t {
			return true
		}
	}
	return false
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}
	if s.hasType(support.WonderOfTheWorld) {
		return nil, ErrWorldWonder
	}
	if s.typeLevel(support.Marketplace) < 1 {
		return nil, ErrNoMarketplace
	}
	if cmd.Gold < support.NPCTradePrice {
		return nil, ErrInsufficientGold
	}
	// The stock as the page summed it: settled to the command's tick, within
	// the storage, with the same Plus bonus. The form's sum must not exceed
	// it (Market::tradeResource checked sum <= stock); what the fields grew
	// between the page and the submit goes, as modifyResource set the stock.
	s.village.Bonus = cmd.ProductionBonus
	stock := s.village.Stock(cmd.CurrentTick)
	var oldTotal, newTotal int64
	capacity := s.village.Capacity()
	for i := range cmd.Resources {
		if cmd.Resources[i] < 0 {
			return nil, ErrNegativeAmount
		}
		oldTotal += stock[i]
		newTotal += cmd.Resources[i]
	}
	if newTotal > oldTotal {
		return nil, ErrTotalChanged
	}
	for i := range cmd.Resources {
		if cmd.Resources[i] > capacity[i] {
			return nil, ErrExceedsStorage
		}
	}
	return []cqrs.Event{
		&events.NPCTradeCompleted{
			WorldID:      cmd.WorldID,
			VillageID:    cmd.VillageID,
			PlayerID:     cmd.PlayerID,
			OldResources: stock,
			NewResources: cmd.Resources,
			GoldSpent:    support.NPCTradePrice,
			Tick:         cmd.CurrentTick,
		},
		&events.ResourcesConsumed{WorldID: cmd.WorldID, VillageID: cmd.VillageID, Amount: stock, Reason: "npc_trade", Tick: cmd.CurrentTick},
		&events.ResourcesReceived{WorldID: cmd.WorldID, VillageID: cmd.VillageID, Amount: cmd.Resources, Source: "npc_trade", Tick: cmd.CurrentTick},
		&events.GoldSpent{
			WorldID:   cmd.WorldID,
			PlayerID:  cmd.PlayerID,
			VillageID: cmd.VillageID,
			Amount:    support.NPCTradePrice,
			Purpose:   "NPC merchant",
			Tick:      cmd.CurrentTick,
		},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}
