package troop_arrival

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var ErrVillageNotFound = errors.New("village not found")

type reinforcement struct {
	fromVillageID uuid.UUID
	fromPlayerID  uuid.UUID
	troops        support.Troops
	armorLevels   map[support.TroopType]int
}

type state struct {
	villageExists  bool
	playerID       uuid.UUID
	tribe          support.Tribe
	speed          int
	resources      support.Resources
	troops         support.Troops
	armorLevels    map[support.TroopType]int
	slotTypes      map[int]support.BuildingType
	slotLevels     map[int]int
	reinforcements map[uuid.UUID]*reinforcement // by movement
	arrived        map[uuid.UUID]bool           // movements handled
}

func initialState() state {
	return state{
		troops:         make(support.Troops),
		armorLevels:    make(map[support.TroopType]int),
		slotTypes:      make(map[int]support.BuildingType),
		slotLevels:     make(map[int]int),
		reinforcements: make(map[uuid.UUID]*reinforcement),
		arrived:        make(map[uuid.UUID]bool),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.playerID = event.PlayerID
		s.tribe = event.Tribe
		s.speed = max(event.SpeedMultiplier, 1)
		s.resources = support.Resources{750, 750, 750, 750}
		for i, t := range event.ResourceFieldLayout {
			if t != 0 {
				s.slotTypes[i+1] = t
			}
		}
	case *events.ResourcesProduced:
		for i := range s.resources {
			s.resources[i] += event.Amount[i]
		}
	case *events.ResourcesReceived:
		for i := range s.resources {
			s.resources[i] += event.Amount[i]
		}
	case *events.ResourcesConsumed:
		for i := range s.resources {
			s.resources[i] -= event.Amount[i]
		}
	case *events.ResourcesRaided:
		for i := range s.resources {
			s.resources[i] -= event.Amount[i]
		}
	case *events.BuildingCompleted:
		s.slotTypes[event.Slot] = event.BuildingType
		s.slotLevels[event.Slot] = event.NewLevel
	case *events.BuildingDemolished:
		s.lower(event.Slot, event.ToLevel)
	case *events.BuildingDestroyed:
		s.lower(event.Slot, event.ToLevel)
	case *events.WallDamaged:
		s.lower(support.WallSlot, event.NewLevel)
	case *events.TroopTrainingCompleted:
		s.troops[event.TroopType] += int64(event.Amount)
	case *events.TroopsSent:
		for tt, n := range event.Troops {
			s.troops[tt] -= n
		}
	case *events.TroopsReturned:
		for tt, n := range event.Troops {
			s.troops[tt] += n
		}
	case *events.TroopsKilled:
		for tt, n := range event.Troops {
			s.troops[tt] -= n
		}
	case *events.TroopUpgradeCompleted:
		if event.UpgradeType == support.ArmorUpgrade {
			s.armorLevels[event.TroopType] = event.NewLevel
		}
	case *events.ReinforcementArrived:
		s.reinforcements[event.MovementID] = &reinforcement{fromVillageID: event.FromVillageID, fromPlayerID: event.FromPlayerID, troops: event.Troops, armorLevels: make(map[support.TroopType]int)}
		s.arrived[event.MovementID] = true
	case *events.BattleResolved:
		s.arrived[event.MovementID] = true
		for movement, losses := range event.ReinforcementLosses {
			if r, ok := s.reinforcements[movement]; ok {
				left := int64(0)
				for tt, n := range losses {
					r.troops[tt] -= n
				}
				for _, n := range r.troops {
					left += n
				}
				if left <= 0 {
					delete(s.reinforcements, movement)
				}
			}
		}
	}
	return s
}

func (s *state) lower(slot, level int) {
	s.slotLevels[slot] = level
	if level == 0 && slot > 18 {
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

func (s state) population() int {
	pop := 0
	for slot, t := range s.slotTypes {
		pop += support.Population(t, s.slotLevels[slot])
	}
	return pop
}

// crannyProtection is what the crannies hide of each resource.
func (s state) crannyProtection() int64 {
	var hidden float64
	for slot, t := range s.slotTypes {
		if t == support.Cranny {
			h, _ := support.BuildingAttribute(support.Cranny, s.slotLevels[slot])
			hidden += h
		}
	}
	return int64(hidden)
}

var _ cqrs.Command = (*ReinforceCommand)(nil)

// ReinforceCommand stations arriving reinforcements in the village.
type ReinforceCommand struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID
	MovementID    uuid.UUID
	FromVillageID uuid.UUID
	FromPlayerID  uuid.UUID
	Troops        support.Troops
}

func (c ReinforceCommand) CommandType() string { return "troop_arrival.ReinforceCommand" }

func (c ReinforceCommand) AggregateID() string { return c.VillageID.String() }

func decideReinforce(s state, cmd ReinforceCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.arrived[cmd.MovementID] {
		return nil, nil
	}
	return []cqrs.Event{
		&events.ReinforcementArrived{WorldID: cmd.WorldID, MovementID: cmd.MovementID, FromVillageID: cmd.FromVillageID, FromPlayerID: cmd.FromPlayerID, ToVillageID: cmd.VillageID, Troops: cmd.Troops},
	}, nil
}

func NewReinforceCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd ReinforceCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideReinforce, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*ResolveBattleCommand)(nil)

// ResolveBattleCommand fights an arriving attack or raid.
type ResolveBattleCommand struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID // the defender
	MovementID      uuid.UUID
	AttackerVillage uuid.UUID
	AttackerPlayer  uuid.UUID
	AttackerTribe   support.Tribe
	Attacker        support.Army
	AttackerPop     int
	BreweryLevel    int
	Raid            bool
	CatapultTarget  support.BuildingType
	CurrentTick     int64
}

func (c ResolveBattleCommand) CommandType() string { return "troop_arrival.ResolveBattleCommand" }

func (c ResolveBattleCommand) AggregateID() string { return c.VillageID.String() }

func decideBattle(s state, cmd ResolveBattleCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.arrived[cmd.MovementID] {
		return nil, nil
	}

	// The defenders: the village's troops, then each reinforcement.
	defenders := []support.Army{{Troops: s.troops, ArmorLevels: s.armorLevels}}
	var movements []uuid.UUID
	for movement, r := range s.reinforcements {
		defenders = append(defenders, support.Army{Troops: r.troops, ArmorLevels: r.armorLevels, FromVillageID: r.fromVillageID.String()})
		movements = append(movements, movement)
	}
	targetSlot, targetLevel := 0, 0
	if cmd.CatapultTarget != 0 {
		for slot, t := range s.slotTypes {
			if t == cmd.CatapultTarget && s.slotLevels[slot] > targetLevel {
				targetSlot, targetLevel = slot, s.slotLevels[slot]
			}
		}
	}
	out := support.Battle(support.BattleInput{
		Attacker:         cmd.Attacker,
		AttackerTribe:    cmd.AttackerTribe,
		AttackerPop:      cmd.AttackerPop,
		BreweryLevel:     cmd.BreweryLevel,
		Defenders:        defenders,
		DefenderTribe:    s.tribe,
		DefenderPop:      s.population(),
		WallLevel:        s.slotLevels[support.WallSlot],
		ResidenceLevel:   max(s.typeLevel(support.Residence), s.typeLevel(support.Palace)),
		StonemasonLevel:  s.typeLevel(support.StonemasonsLodge),
		CatapultTarget:   cmd.CatapultTarget,
		CatapultTargetLv: targetLevel,
		Raid:             cmd.Raid,
	})

	loot := support.Loot(out.Bounty, s.resources, s.crannyProtection())
	before, after := sumTroops(defenders), make(support.Troops)
	for tt, n := range before {
		after[tt] = n
	}
	for _, losses := range out.DefenderLosses {
		for tt, n := range losses {
			after[tt] -= n
		}
	}
	reinforcementLosses := make(map[uuid.UUID]support.Troops)
	for i, movement := range movements {
		reinforcementLosses[movement] = out.DefenderLosses[i+1]
	}
	battleID := uuid.New()
	evts := []cqrs.Event{
		&events.BattleResolved{
			WorldID:              cmd.WorldID,
			BattleID:             battleID,
			AttackID:             cmd.MovementID,
			MovementID:           cmd.MovementID,
			AttackerVillage:      cmd.AttackerVillage,
			AttackerPlayer:       cmd.AttackerPlayer,
			DefenderVillage:      cmd.VillageID,
			AttackerTroopsBefore: cmd.Attacker.Troops,
			AttackerTroopsAfter:  out.Survivors,
			DefenderTroopsBefore: before,
			DefenderTroopsAfter:  after,
			AttackerWon:          out.AttackerWon,
			ResourcesLooted:      loot,
			WallDamage:           s.slotLevels[support.WallSlot] - out.WallLevelAfter,
			BuildingDamage:       buildingDamage(targetSlot, targetLevel, out.TargetLvAfter),
			Raid:                 cmd.Raid,
			ReinforcementLosses:  reinforcementLosses,
			ResolvedTick:         cmd.CurrentTick,
		},
	}
	if len(out.DefenderLosses) > 0 && len(out.DefenderLosses[0]) > 0 {
		evts = append(evts, &events.TroopsKilled{WorldID: cmd.WorldID, VillageID: cmd.VillageID, OwnerID: s.playerID, BattleID: battleID, Troops: out.DefenderLosses[0]})
	}
	if loot != (support.Resources{}) {
		evts = append(evts, &events.ResourcesRaided{WorldID: cmd.WorldID, AttackerVillage: cmd.AttackerVillage, DefenderVillage: cmd.VillageID, Amount: loot, CarryCapacity: out.Bounty})
	}
	if wall := s.slotLevels[support.WallSlot]; out.WallLevelAfter < wall {
		rams := 0
		for tt, n := range cmd.Attacker.Troops {
			if support.IsRam(tt) {
				rams += int(n)
			}
		}
		evts = append(evts, &events.WallDamaged{WorldID: cmd.WorldID, VillageID: cmd.VillageID, BattleID: battleID, OldLevel: wall, NewLevel: out.WallLevelAfter, RamsUsed: rams})
	}
	if targetSlot != 0 && out.TargetLvAfter < targetLevel {
		catapults := 0
		for tt, n := range cmd.Attacker.Troops {
			if support.IsCatapult(tt) {
				catapults += int(n)
			}
		}
		evts = append(evts, &events.BuildingDestroyed{WorldID: cmd.WorldID, VillageID: cmd.VillageID, AttackerID: cmd.AttackerPlayer, BuildingType: cmd.CatapultTarget, Slot: targetSlot, FromLevel: targetLevel, ToLevel: out.TargetLvAfter, CatapultsUsed: catapults})
	}
	return evts, nil
}

func sumTroops(armies []support.Army) support.Troops {
	total := make(support.Troops)
	for _, a := range armies {
		for tt, n := range a.Troops {
			if n > 0 {
				total[tt] += n
			}
		}
	}
	return total
}

func buildingDamage(slot, before, after int) map[int]int {
	if slot == 0 || after >= before {
		return nil
	}
	return map[int]int{slot: before - after}
}

func NewResolveBattleCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd ResolveBattleCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideBattle, cqrs.WithStreamState(cqrs.StreamExists{}))
}
