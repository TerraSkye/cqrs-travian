package troop_arrival

import (
	"context"
	"cqrs-travian/engine/economy"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"
	"maps"
	"math"
	"slices"
	"sort"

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
	village        economy.Village // the stock and what produces it
	villageExists  bool
	playerID       uuid.UUID
	tribe          support.Tribe
	speed          int
	isCapital      bool
	troops         support.Troops
	armorLevels    map[support.TroopType]int
	slotTypes      map[int]support.BuildingType
	slotLevels     map[int]int
	reinforcements map[uuid.UUID]*reinforcement // by movement
	arrived        map[uuid.UUID]bool           // movements handled
	loyalty        float64                      // at loyaltyTick, before regeneration
	loyaltyTick    int64
	celebrationEnd int64 // of a great celebration, 0 for none
}

func initialState() state {
	return state{
		troops:         make(support.Troops),
		armorLevels:    make(map[support.TroopType]int),
		slotTypes:      make(map[int]support.BuildingType),
		slotLevels:     make(map[int]int),
		reinforcements: make(map[uuid.UUID]*reinforcement),
		arrived:        make(map[uuid.UUID]bool),
		loyalty:        support.StartingLoyalty,
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	s.village.Apply(envelope)
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.playerID = event.PlayerID
		s.tribe = event.Tribe
		s.speed = max(event.SpeedMultiplier, 1)
		s.isCapital = event.IsCapital
		for i, t := range event.ResourceFieldLayout {
			if t != 0 {
				s.slotTypes[i+1] = t
			}
		}
	case *events.VillageConquered:
		// The village changes hands with no troops of its own, no armour
		// upgrades and loyalty 0 (Automation::sendunitsComplete); the
		// reinforcements stationed in it stay (Automation.php:2001-2003 only
		// deleted the ones it had sent elsewhere).
		s.playerID = event.NewOwnerID
		s.tribe = event.Tribe
		s.troops = make(support.Troops)
		s.armorLevels = make(map[support.TroopType]int)
		s.loyalty = 0
		s.loyaltyTick = event.Tick
		s.celebrationEnd = 0
	case *events.LoyaltyChanged:
		s.loyalty = float64(event.NewLoyalty)
		s.loyaltyTick = event.Tick
	case *events.CelebrationStarted:
		if event.Type == support.GreatCelebration {
			s.celebrationEnd = event.EndTick
		}
	case *events.CelebrationCompleted:
		if event.Type == support.GreatCelebration {
			s.celebrationEnd = 0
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
	case *events.TroopsStarved:
		for tt, n := range event.Own {
			s.troops[tt] -= n
		}
		for movement, dead := range event.Reinforcements {
			s.takeFromParty(movement, dead)
		}
	case *events.TroopUpgradeCompleted:
		if event.UpgradeType == support.ArmorUpgrade {
			s.armorLevels[event.TroopType] = event.NewLevel
		}
	case *events.ReinforcementArrived:
		s.reinforcements[event.MovementID] = &reinforcement{fromVillageID: event.FromVillageID, fromPlayerID: event.FromPlayerID, troops: maps.Clone(event.Troops), armorLevels: make(map[support.TroopType]int)}
		s.arrived[event.MovementID] = true
	case *events.SpyMissionCompleted:
		s.arrived[event.MovementID] = true
	case *events.BattleResolved:
		s.arrived[event.MovementID] = true
		for movement, losses := range event.ReinforcementLosses {
			s.takeFromParty(movement, losses)
		}
	case *events.ReinforcementRecalled:
		// Sent back home: they no longer defend here.
		s.takeFromParty(event.MovementID, event.Troops)
	}
	return s
}

// takeFromParty takes troops off a stationed party, forgetting it when
// nobody is left.
func (s *state) takeFromParty(movement uuid.UUID, troops support.Troops) {
	r, ok := s.reinforcements[movement]
	if !ok {
		return
	}
	left := int64(0)
	for tt, n := range troops {
		r.troops[tt] -= n
	}
	for _, n := range r.troops {
		left += n
	}
	if left <= 0 {
		delete(s.reinforcements, movement)
	}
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

func (s state) crannyLevels() []int {
	var levels []int
	for slot, t := range s.slotTypes {
		if t == support.Cranny {
			levels = append(levels, s.slotLevels[slot])
		}
	}
	return levels
}

// crannyProtection is what the crannies hide of each resource.
func (s state) crannyProtection() int64 {
	var hidden float64
	for _, level := range s.crannyLevels() {
		h, _ := support.BuildingAttribute(support.Cranny, level)
		hidden += h
	}
	return int64(hidden)
}

// defenders are the village's troops, then each reinforcement, with the
// movements the reinforcements came by.
func (s state) defenders() ([]support.Army, []uuid.UUID) {
	defenders := []support.Army{{Troops: s.troops, ArmorLevels: s.armorLevels}}
	movements := make([]uuid.UUID, 0, len(s.reinforcements))
	for movement := range s.reinforcements {
		movements = append(movements, movement)
	}
	sort.Slice(movements, func(i, j int) bool { return movements[i].String() < movements[j].String() })
	for _, movement := range movements {
		r := s.reinforcements[movement]
		defenders = append(defenders, support.Army{Troops: r.troops, ArmorLevels: r.armorLevels, FromVillageID: r.fromVillageID.String()})
	}
	return defenders, movements
}

var _ cqrs.Command = (*ReinforceCommand)(nil)

// ReinforceCommand stations arriving reinforcements in the village, at
// CurrentTick (side-loaded by the troop_movement processor): they eat
// here from then on.
type ReinforceCommand struct {
	WorldID       uuid.UUID
	VillageID     uuid.UUID
	MovementID    uuid.UUID
	FromVillageID uuid.UUID
	FromPlayerID  uuid.UUID
	Troops        support.Troops
	CurrentTick   int64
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
		&events.ReinforcementArrived{WorldID: cmd.WorldID, MovementID: cmd.MovementID, FromVillageID: cmd.FromVillageID, FromPlayerID: cmd.FromPlayerID, ToVillageID: cmd.VillageID, Troops: cmd.Troops, Tick: cmd.CurrentTick},
	}, nil
}

func NewReinforceCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd ReinforceCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideReinforce, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*ScoutCommand)(nil)

// ScoutCommand resolves an arriving scouting party (Battle::calculateBattle
// type 1): only the village's scouts defend, and the party reports what
// Option asked for. The stock reported is settled up to CurrentTick with
// the defender's Plus bonus (DefenderProductionBonus, side-loaded by the
// troop_movement processor from plus_features).
type ScoutCommand struct {
	WorldID                 uuid.UUID
	VillageID               uuid.UUID // the scouted village
	MovementID              uuid.UUID
	AttackerVillage         uuid.UUID
	AttackerPlayer          uuid.UUID
	AttackerTribe           support.Tribe
	Attacker                support.Army
	AttackerPop             int
	BreweryLevel            int
	DefenderPop             int // the defending player's population; 0 falls back to the village's
	DefenderProductionBonus [4]int
	Option                  support.ScoutOption
	CurrentTick             int64
}

func (c ScoutCommand) CommandType() string { return "troop_arrival.ScoutCommand" }

func (c ScoutCommand) AggregateID() string { return c.VillageID.String() }

func decideScout(s state, cmd ScoutCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.arrived[cmd.MovementID] {
		return nil, nil
	}
	defenders, _ := s.defenders()
	defenderPop := cmd.DefenderPop
	if defenderPop <= 0 {
		defenderPop = s.population()
	}
	out := support.Scouting(support.ScoutInput{
		Attacker:      cmd.Attacker,
		AttackerTribe: cmd.AttackerTribe,
		AttackerPop:   cmd.AttackerPop,
		BreweryLevel:  cmd.BreweryLevel,
		Defenders:     defenders,
		DefenderTribe: s.tribe,
		DefenderPop:   defenderPop,
		WallLevel:     s.slotLevels[support.WallSlot],
	})
	var sent, lost, defenderScouts int64
	for _, n := range cmd.Attacker.Troops {
		if n > 0 {
			sent += n
		}
	}
	for _, n := range out.Losses {
		lost += n
	}
	for _, d := range defenders {
		for tt, n := range d.Troops {
			if support.IsScout(tt) && n > 0 {
				defenderScouts += n
			}
		}
	}
	evt := &events.SpyMissionCompleted{
		WorldID:         cmd.WorldID,
		MissionID:       uuid.New(),
		MovementID:      cmd.MovementID,
		AttackerVillage: cmd.AttackerVillage,
		AttackerPlayer:  cmd.AttackerPlayer,
		DefenderVillage: cmd.VillageID,
		DefenderPlayer:  s.playerID,
		Success:         sent > lost,
		SpiesSent:       int(sent),
		SpiesLost:       int(lost),
		DefenderSpies:   int(defenderScouts),
		Option:          cmd.Option,
		Detected:        out.Detected,
		ScoutsSent:      cmd.Attacker.Troops,
		ScoutsLost:      out.Losses,
		ResolvedTick:    cmd.CurrentTick,
	}
	// Only a surviving scout reports anything (Automation $data_fail).
	if evt.Success {
		evt.TroopsFound = sumTroops(defenders)
		switch cmd.Option {
		case support.ScoutDefences:
			evt.DefensesFound = true
			evt.WallLevel = s.slotLevels[support.WallSlot]
			evt.ResidenceLevel = s.typeLevel(support.Residence)
			evt.PalaceLevel = s.typeLevel(support.Palace)
			evt.CrannyCapacity = support.CrannyCapacity(s.tribe, s.crannyLevels())
		default:
			s.village.Bonus = cmd.DefenderProductionBonus
			for i, n := range s.village.Stock(cmd.CurrentTick) {
				evt.ResourcesFound[i] = max(n, 0)
			}
		}
	}
	return []cqrs.Event{evt}, nil
}

func NewScoutCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd ScoutCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideScout, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*ResolveBattleCommand)(nil)

// ResolveBattleCommand fights an arriving attack or raid. The rolls are
// side-loaded by the troop_movement processor: CatapultRolls pick where
// each row of catapults lands when its target is random or gone, and
// LoyaltyRolls (one per chief sent, in the tribe's range) are what each
// surviving chief takes off the loyalty. The attacker's culture points,
// villages and free expansion slots, both players' populations and the
// defender's villages come from the troops_en_route read model.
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
	CatapultTarget2 support.BuildingType
	TwoCatapultRows bool
	CatapultRolls   []int
	LoyaltyRolls    []int

	AttackerCelebrating        bool
	AttackerCulturePoints      int64
	AttackerVillages           int
	AttackerFreeExpansionSlots int
	DefenderPop                int // 0 falls back to the village's own population
	DefenderVillages           int
	DefenderProductionBonus    [4]int // the defender's Plus bonus, for the stock the loot comes from
	CurrentTick                int64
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

	defenders, movements := s.defenders()
	defenderPop := cmd.DefenderPop
	if defenderPop <= 0 {
		defenderPop = s.population()
	}
	residenceBefore := max(s.typeLevel(support.Residence), s.typeLevel(support.Palace))
	out := support.Battle(support.BattleInput{
		Attacker:        cmd.Attacker,
		AttackerTribe:   cmd.AttackerTribe,
		AttackerPop:     cmd.AttackerPop,
		BreweryLevel:    cmd.BreweryLevel,
		Defenders:       defenders,
		DefenderTribe:   s.tribe,
		DefenderPop:     defenderPop,
		WallLevel:       s.slotLevels[support.WallSlot],
		ResidenceLevel:  residenceBefore,
		StonemasonLevel: s.typeLevel(support.StonemasonsLodge),
		Raid:            cmd.Raid,
	})

	s.village.Bonus = cmd.DefenderProductionBonus
	loot := support.Loot(out.Bounty, s.village.Stock(cmd.CurrentTick), s.crannyProtection())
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
	battle := &events.BattleResolved{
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
		Raid:                 cmd.Raid,
		ReinforcementLosses:  reinforcementLosses,
		ResolvedTick:         cmd.CurrentTick,
	}
	evts := []cqrs.Event{battle}
	if len(out.DefenderLosses) > 0 && len(out.DefenderLosses[0]) > 0 {
		evts = append(evts, &events.TroopsKilled{WorldID: cmd.WorldID, VillageID: cmd.VillageID, OwnerID: s.playerID, BattleID: battleID, Troops: out.DefenderLosses[0], Tick: cmd.CurrentTick})
	}
	if loot != (support.Resources{}) {
		evts = append(evts, &events.ResourcesRaided{WorldID: cmd.WorldID, AttackerVillage: cmd.AttackerVillage, DefenderVillage: cmd.VillageID, Amount: loot, CarryCapacity: out.Bounty, Tick: cmd.CurrentTick})
	}

	// The buildings as the siege leaves them.
	levels := make(map[int]int, len(s.slotLevels))
	for slot, level := range s.slotLevels {
		levels[slot] = level
	}
	if wall := s.slotLevels[support.WallSlot]; out.WallLevelAfter < wall {
		levels[support.WallSlot] = out.WallLevelAfter
		evts = append(evts, &events.WallDamaged{WorldID: cmd.WorldID, VillageID: cmd.VillageID, BattleID: battleID, OldLevel: wall, NewLevel: out.WallLevelAfter, RamsUsed: count(cmd.Attacker.Troops, support.IsRam), Tick: cmd.CurrentTick})
	}

	// Catapults: each row lands on its target, or on any standing building
	// when the target is random or gone (Automation::sendunitsComplete);
	// two rows share the damage.
	if out.CatapultDamage > 0 {
		targets := []support.BuildingType{cmd.CatapultTarget}
		if cmd.TwoCatapultRows {
			targets = append(targets, cmd.CatapultTarget2)
		}
		battle.BuildingDamage = make(map[int]int)
		for i, target := range targets {
			roll := 0
			if i < len(cmd.CatapultRolls) {
				roll = cmd.CatapultRolls[i]
			}
			battle.CatapultRolls = append(battle.CatapultRolls, roll)
			slot := support.CatapultTargetSlot(s.slotTypes, levels, target, roll)
			battle.CatapultTargets = append(battle.CatapultTargets, slot)
			if slot == 0 {
				continue // nothing left to destroy
			}
			from := levels[slot]
			to := support.NewBuildingLevel(from, out.CatapultDamage/float64(len(targets)))
			if to < from {
				levels[slot] = to
				battle.BuildingDamage[slot] += from - to
				evts = append(evts, &events.BuildingDestroyed{WorldID: cmd.WorldID, VillageID: cmd.VillageID, AttackerID: cmd.AttackerPlayer, BuildingType: s.slotTypes[slot], Slot: slot, FromLevel: from, ToLevel: to, CatapultsUsed: count(cmd.Attacker.Troops, support.IsCatapult), Tick: cmd.CurrentTick})
			}
		}
	}

	// Chiefs (Automation::sendunitsComplete "chiefing village").
	chiefs := count(out.Survivors, support.IsChief)
	if chiefs > 0 {
		evts = append(evts, s.chiefs(cmd, battle, out, chiefs, residenceBefore, levels)...)
	}
	if battle.Conquered {
		// The village changes hands with its stock: no loot movement when
		// chiefing (Automation.php:2385-2388).
		battle.ResourcesLooted = support.Resources{}
		evts = slices.DeleteFunc(evts, func(e cqrs.Event) bool { _, raided := e.(*events.ResourcesRaided); return raided })
	}
	return evts, nil
}

// chiefs resolves what the surviving chiefs achieve: nothing in a raid,
// nothing without the culture points for another village, a free
// expansion slot and a target that is neither a capital nor its owner's
// last village, nothing while the target's Residence or Palace stands;
// otherwise each takes its roll off the loyalty, and at 0 the village
// changes hands.
func (s state) chiefs(cmd ResolveBattleCommand, battle *events.BattleResolved, out support.BattleOutcome, chiefs int, residenceBefore int, levels map[int]int) []cqrs.Event {
	switch {
	case cmd.Raid:
		battle.ChiefOutcome = support.ChiefRaid
		return nil
	case cmd.AttackerCulturePoints < support.CulturePointsNeeded(cmd.AttackerVillages+1, s.speed):
		battle.ChiefOutcome = support.ChiefNoCulturePoints
		return nil
	case cmd.DefenderVillages <= 1 || s.isCapital || cmd.AttackerFreeExpansionSlots <= 0:
		battle.ChiefOutcome = support.ChiefCannotTakeOver
		return nil
	}
	for slot, t := range s.slotTypes {
		if (t == support.Residence || t == support.Palace) && levels[slot] > 0 {
			battle.ChiefOutcome = support.ChiefResidenceStanding
			return nil
		}
	}
	rolls := cmd.LoyaltyRolls
	if len(rolls) > chiefs {
		rolls = rolls[:chiefs]
	}
	brewery := cmd.AttackerTribe == support.Teutons && cmd.BreweryLevel > 0
	reduction := support.LoyaltyReduction(rolls, cmd.AttackerCelebrating, s.celebrationEnd > cmd.CurrentTick, out.Morale, brewery)
	current := support.LoyaltyRegenerated(s.loyalty, residenceBefore, cmd.CurrentTick-s.loyaltyTick, s.speed)
	left := current - reduction
	battle.LoyaltyRolls = rolls
	battle.LoyaltyBefore = int(math.Floor(current))
	battle.LoyaltyAfter = int(math.Floor(max(left, 0)))
	battle.LoyaltyChange = battle.LoyaltyBefore - battle.LoyaltyAfter
	loyalty := &events.LoyaltyChanged{WorldID: cmd.WorldID, VillageID: cmd.VillageID, OldLoyalty: battle.LoyaltyBefore, NewLoyalty: battle.LoyaltyAfter, AttackerID: cmd.AttackerPlayer, BattleID: battle.BattleID, Reduction: int(math.Round(reduction)), Rolls: rolls, Tick: cmd.CurrentTick}
	if left > 0 {
		battle.ChiefOutcome = support.ChiefLoyaltyLowered
		return []cqrs.Event{loyalty}
	}

	// Conquered.
	battle.ChiefOutcome = support.ChiefConquered
	battle.Conquered = true
	evts := []cqrs.Event{
		loyalty,
		&events.VillageConquered{WorldID: cmd.WorldID, VillageID: cmd.VillageID, PreviousOwnerID: s.playerID, NewOwnerID: cmd.AttackerPlayer, LoyaltyReduction: battle.LoyaltyChange, BattleID: battle.BattleID, AttackerVillage: cmd.AttackerVillage, Tribe: cmd.AttackerTribe, Tick: cmd.CurrentTick},
	}
	defenderPop := cmd.DefenderPop
	if defenderPop <= 0 {
		defenderPop = s.population()
	}
	for _, change := range support.ConquestLevels(s.slotTypes, levels, cmd.AttackerPop > defenderPop) {
		if change.Slot == support.WallSlot {
			evts = append(evts, &events.WallDamaged{WorldID: cmd.WorldID, VillageID: cmd.VillageID, BattleID: battle.BattleID, OldLevel: change.From, NewLevel: change.To, Tick: cmd.CurrentTick})
		} else {
			evts = append(evts, &events.BuildingDestroyed{WorldID: cmd.WorldID, VillageID: cmd.VillageID, AttackerID: cmd.AttackerPlayer, BuildingType: change.Type, Slot: change.Slot, FromLevel: change.From, ToLevel: change.To, Tick: cmd.CurrentTick})
		}
	}
	// One chief settles; the other survivors stay as the village's
	// reinforcement from the attacker's village.
	if stationed := stationed(out.Survivors); len(stationed) > 0 {
		evts = append(evts, &events.ReinforcementArrived{WorldID: cmd.WorldID, MovementID: cmd.MovementID, FromVillageID: cmd.AttackerVillage, FromPlayerID: cmd.AttackerPlayer, ToVillageID: cmd.VillageID, Troops: stationed, Tick: cmd.CurrentTick})
	}
	return evts
}

// stationed is the party minus the chief that settled.
func stationed(survivors support.Troops) support.Troops {
	out := make(support.Troops)
	settled := false
	for tt, n := range survivors {
		if n <= 0 {
			continue
		}
		if support.IsChief(tt) && !settled {
			n--
			settled = true
		}
		if n > 0 {
			out[tt] = n
		}
	}
	return out
}

func count(troops support.Troops, is func(support.TroopType) bool) int {
	n := 0
	for tt, c := range troops {
		if is(tt) && c > 0 {
			n += int(c)
		}
	}
	return n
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

func NewResolveBattleCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd ResolveBattleCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideBattle, cqrs.WithStreamState(cqrs.StreamExists{}))
}
