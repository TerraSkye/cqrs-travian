package complete_troop_upgrade

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrVillageNotFound = errors.New("village not found")
	ErrNoActiveUpgrade = errors.New("no matching upgrade in progress")
)

var _ cqrs.Command = (*Command)(nil)

// Command is dispatched by automation when a running Blacksmith/Armoury
// upgrade's EndTick is reached.
type Command struct {
	WorldID     uuid.UUID
	VillageID   uuid.UUID
	TroopType   support.TroopType
	UpgradeType support.SmithyUpgradeType
	NewLevel    int
}

func (c Command) CommandType() string { return "complete_troop_upgrade.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type activeUpgrade struct {
	troopType support.TroopType
	present   bool
}

type state struct {
	villageExists bool
	// Blacksmith and Armoury each process at most one upgrade at a time.
	activeWeapon activeUpgrade
	activeArmor  activeUpgrade
	weaponLevel  map[support.TroopType]int
	armorLevel   map[support.TroopType]int
}

func initialState() state {
	return state{
		weaponLevel: make(map[support.TroopType]int),
		armorLevel:  make(map[support.TroopType]int),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
	case *events.VillageConquered:
		// Conquest resets the smithies and cancels their work.
		s.activeWeapon = activeUpgrade{}
		s.activeArmor = activeUpgrade{}
		s.weaponLevel = make(map[support.TroopType]int)
		s.armorLevel = make(map[support.TroopType]int)
	case *events.TroopUpgradeStarted:
		if event.UpgradeType == support.WeaponUpgrade {
			s.activeWeapon = activeUpgrade{troopType: event.TroopType, present: true}
		} else {
			s.activeArmor = activeUpgrade{troopType: event.TroopType, present: true}
		}
	case *events.TroopUpgradeCompleted:
		if event.UpgradeType == support.WeaponUpgrade {
			s.activeWeapon = activeUpgrade{}
			s.weaponLevel[event.TroopType] = event.NewLevel
		} else {
			s.activeArmor = activeUpgrade{}
			s.armorLevel[event.TroopType] = event.NewLevel
		}
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}

	var active activeUpgrade
	var currentLevel int
	if cmd.UpgradeType == support.WeaponUpgrade {
		active = s.activeWeapon
		currentLevel = s.weaponLevel[cmd.TroopType]
	} else {
		active = s.activeArmor
		currentLevel = s.armorLevel[cmd.TroopType]
	}

	// Idempotent: this level (or beyond) has already been recorded.
	if currentLevel >= cmd.NewLevel {
		return nil, nil
	}
	if !active.present || active.troopType != cmd.TroopType {
		return nil, ErrNoActiveUpgrade
	}

	return []cqrs.Event{
		&events.TroopUpgradeCompleted{
			WorldID:     cmd.WorldID,
			VillageID:   cmd.VillageID,
			TroopType:   cmd.TroopType,
			UpgradeType: cmd.UpgradeType,
			NewLevel:    cmd.NewLevel,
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
