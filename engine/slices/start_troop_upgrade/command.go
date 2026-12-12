package start_troop_upgrade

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
	ErrVillageNotFound          = errors.New("village not found")
	ErrNotVillageOwner          = errors.New("player does not own this village")
	ErrInvalidTroopType         = errors.New("troop type cannot be upgraded")
	ErrWrongTribe               = errors.New("troop type does not belong to player's tribe")
	ErrNotResearched            = errors.New("troop type must be researched before its weapon/armor can be upgraded")
	ErrAlreadyMaxLevel          = errors.New("troop type is already at maximum weapon/armor level")
	ErrUpgradeCapReached        = errors.New("smithy level does not permit a further upgrade")
	ErrUpgradeAlreadyInProgress = errors.New("another upgrade is already in progress at this smithy")
	ErrInsufficientResources    = errors.New("insufficient resources")
)

var _ cqrs.Command = (*Command)(nil)

// Command starts a Blacksmith (weapon) or Armoury (armor) upgrade for
// troopType. CurrentTick is side-loaded by the caller, per the project's
// tick-scheduling convention; the stock is settled up to it before the
// cost is checked. ProductionBonus is the player's Plus production bonus
// per resource in percent, side-loaded from the village_overview
// (plus_features) read model.
type Command struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	PlayerID        uuid.UUID
	TroopType       support.TroopType
	UpgradeType     support.SmithyUpgradeType
	CurrentTick     int64
	ProductionBonus [4]int
}

func (c Command) CommandType() string { return "start_troop_upgrade.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	village        economy.Village // the stock and what produces it
	speed          int             // the world's speed multiplier
	villageExists  bool
	playerID       uuid.UUID
	tribe          support.Tribe
	buildingLevels map[support.BuildingType]int
	researched     map[support.TroopType]bool
	weaponLevel    map[support.TroopType]int
	armorLevel     map[support.TroopType]int
	blacksmithBusy bool
	armouryBusy    bool
}

func initialState() state {
	return state{
		buildingLevels: make(map[support.BuildingType]int),
		researched:     make(map[support.TroopType]bool),
		weaponLevel:    make(map[support.TroopType]int),
		armorLevel:     make(map[support.TroopType]int),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	s.village.Apply(envelope)
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.speed = max(event.SpeedMultiplier, 1)
		s.playerID = event.PlayerID
		s.tribe = event.Tribe

	case *events.VillageConquered:
		// Conquest resets the smithies (legacy abdata) and the Academy.
		s.playerID = event.NewOwnerID
		s.tribe = event.Tribe
		s.researched = make(map[support.TroopType]bool)
		s.weaponLevel = make(map[support.TroopType]int)
		s.armorLevel = make(map[support.TroopType]int)
		s.blacksmithBusy = false
		s.armouryBusy = false

	case *events.BuildingCompleted:
		if event.NewLevel > s.buildingLevels[event.BuildingType] {
			s.buildingLevels[event.BuildingType] = event.NewLevel
		}

	case *events.BuildingDemolished:
		s.buildingLevels[event.BuildingType] = event.ToLevel

	case *events.ResearchCompleted:
		s.researched[event.TroopType] = true

	case *events.TroopUpgradeStarted:
		if event.UpgradeType == support.WeaponUpgrade {
			s.blacksmithBusy = true
		} else {
			s.armouryBusy = true
		}

	case *events.TroopUpgradeCompleted:
		if event.UpgradeType == support.WeaponUpgrade {
			s.blacksmithBusy = false
			s.weaponLevel[event.TroopType] = event.NewLevel
		} else {
			s.armouryBusy = false
			s.armorLevel[event.TroopType] = event.NewLevel
		}
	}
	return s
}

// troopTribe returns the tribe that owns the given troop type.
func troopTribe(tt support.TroopType) (support.Tribe, bool) {
	switch {
	case tt >= 1 && tt <= 10:
		return support.Roman, true
	case tt >= 11 && tt <= 20:
		return support.Teutons, true
	case tt >= 21 && tt <= 30:
		return support.Gual, true
	default:
		return "", false
	}
}

// decide implements the T3.6 smithy upgrade rule (ported from
// GameEngine/Technology.php upgradeSword/upgradeArmour):
//   - Blacksmith (weapon) and Armoury (armor) are separate queues, each
//     processing one upgrade at a time (this project does not model the
//     Plus-account extra queue depth, consistent with queue_building).
//   - The troop type must already be researched, UNLESS it's each tribe's
//     basic unit (TroopType % 10 == 1), which needs no research.
//   - The upgrade level cannot exceed the smithy's own building level.
//   - Cost/duration for a given troop type is identical whether upgrading
//     weapon or armor (the legacy source uses the same per-unit table for
//     both — see engine/data/troop_upgrades.go).
func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}

	expectedTribe, ok := troopTribe(cmd.TroopType)
	if !ok {
		return nil, ErrInvalidTroopType
	}
	if s.tribe != expectedTribe {
		return nil, ErrWrongTribe
	}

	if _, _, ok := support.TroopUpgradeCost(cmd.TroopType, 0); !ok {
		return nil, ErrInvalidTroopType
	}

	if int(cmd.TroopType)%10 != 1 && !s.researched[cmd.TroopType] {
		return nil, ErrNotResearched
	}

	var currentLevel int
	var smithy support.BuildingType
	if cmd.UpgradeType == support.WeaponUpgrade {
		currentLevel = s.weaponLevel[cmd.TroopType]
		smithy = support.Blacksmith
	} else {
		currentLevel = s.armorLevel[cmd.TroopType]
		smithy = support.Armoury
	}

	if currentLevel >= support.MaxTroopUpgradeLevel {
		return nil, ErrAlreadyMaxLevel
	}
	if currentLevel >= s.buildingLevels[smithy] {
		return nil, ErrUpgradeCapReached
	}

	if cmd.UpgradeType == support.WeaponUpgrade && s.blacksmithBusy {
		return nil, ErrUpgradeAlreadyInProgress
	}
	if cmd.UpgradeType == support.ArmorUpgrade && s.armouryBusy {
		return nil, ErrUpgradeAlreadyInProgress
	}

	cost, durationSecs, ok := support.TroopUpgradeCost(cmd.TroopType, currentLevel)
	if !ok {
		return nil, ErrInvalidTroopType
	}

	s.village.Bonus = cmd.ProductionBonus
	if !s.village.CanAfford(cost, cmd.CurrentTick) {
		return nil, ErrInsufficientResources
	}

	endTick := cmd.CurrentTick + support.TicksFor(durationSecs, s.speed)

	return []cqrs.Event{
		&events.TroopUpgradeStarted{
			WorldID:     cmd.WorldID,
			VillageID:   cmd.VillageID,
			TroopType:   cmd.TroopType,
			UpgradeType: cmd.UpgradeType,
			FromLevel:   currentLevel,
			ToLevel:     currentLevel + 1,
			Cost:        cost,
			StartTick:   cmd.CurrentTick,
			EndTick:     endTick,
		},
		&events.ResourcesConsumed{
			WorldID:   cmd.WorldID,
			VillageID: cmd.VillageID,
			Amount:    cost,
			Reason:    "troop_upgrade_started",
			Tick:      cmd.CurrentTick,
		},
	}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(
		eventStore,
		initialState,
		evolve,
		decide,
		cqrs.WithStreamState(cqrs.StreamExists{}))
}
