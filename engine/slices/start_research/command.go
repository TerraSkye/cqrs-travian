package start_research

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
	ErrVillageNotFound           = errors.New("village not found")
	ErrNotVillageOwner           = errors.New("player does not own this village")
	ErrInvalidTroopType          = errors.New("troop type does not require research")
	ErrWrongTribe                = errors.New("troop type does not belong to player's tribe")
	ErrAlreadyResearched         = errors.New("troop type is already researched")
	ErrResearchAlreadyInProgress = errors.New("another research is already in progress")
	ErrRequirementsNotMet        = errors.New("building requirements for this research are not met")
	ErrInsufficientResources     = errors.New("insufficient resources")
)

var _ cqrs.Command = (*Command)(nil)

// Command starts research for troopType. CurrentTick is side-loaded by the
// caller (read from the ServerClock read model), per the project's
// tick-based scheduling convention (see EVENTMODELING.md); the stock is
// settled up to it before the cost is checked. ProductionBonus is the
// player's Plus production bonus per resource in percent, side-loaded from
// the village_overview (plus_features) read model.
type Command struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	PlayerID        uuid.UUID
	TroopType       support.TroopType
	CurrentTick     int64
	ProductionBonus [4]int
}

func (c Command) CommandType() string { return "start_research.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	village        economy.Village // the stock and what produces it
	speed          int             // the world's speed multiplier
	villageExists  bool
	playerID       uuid.UUID
	tribe          support.Tribe
	buildingLevels map[support.BuildingType]int
	researched     map[support.TroopType]bool
	researchActive bool
}

func initialState() state {
	return state{
		buildingLevels: make(map[support.BuildingType]int),
		researched:     make(map[support.TroopType]bool),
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
		// Conquest resets the Academy: the research done is lost (legacy
		// tdata) and the research in progress cancelled.
		s.playerID = event.NewOwnerID
		s.tribe = event.Tribe
		s.researched = make(map[support.TroopType]bool)
		s.researchActive = false

	case *events.BuildingCompleted:
		if event.NewLevel > s.buildingLevels[event.BuildingType] {
			s.buildingLevels[event.BuildingType] = event.NewLevel
		}

	case *events.BuildingDemolished:
		s.buildingLevels[event.BuildingType] = event.ToLevel

	case *events.ResearchStarted:
		s.researchActive = true

	case *events.ResearchCompleted:
		s.researchActive = false
		s.researched[event.TroopType] = true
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

// decide implements the T3.6 research rule (ported from
// GameEngine/Technology.php meetRRequirement/researchTech): the Academy
// researches exactly one technology at a time per village; each troop type
// has a fixed Academy-level + secondary-building-level requirement; once
// researched, a troop type stays researched permanently.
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

	req, ok := support.ResearchRequirementFor(cmd.TroopType)
	if !ok {
		return nil, ErrInvalidTroopType
	}

	if s.researched[cmd.TroopType] {
		return nil, ErrAlreadyResearched
	}
	if s.researchActive {
		return nil, ErrResearchAlreadyInProgress
	}

	if s.buildingLevels[support.Academy] < req.AcademyLevel {
		return nil, ErrRequirementsNotMet
	}
	if s.buildingLevels[req.SecondaryBuilding] < req.SecondaryLevel {
		return nil, ErrRequirementsNotMet
	}

	cost, durationSecs, ok := support.ResearchCost(cmd.TroopType)
	if !ok {
		return nil, ErrInvalidTroopType
	}

	s.village.Bonus = cmd.ProductionBonus
	if !s.village.CanAfford(cost, cmd.CurrentTick) {
		return nil, ErrInsufficientResources
	}

	endTick := cmd.CurrentTick + support.TicksFor(durationSecs, s.speed)

	return []cqrs.Event{
		&events.ResearchStarted{
			WorldID:   cmd.WorldID,
			VillageID: cmd.VillageID,
			TroopType: cmd.TroopType,
			Cost:      cost,
			StartTick: cmd.CurrentTick,
			EndTick:   endTick,
		},
		&events.ResourcesConsumed{
			WorldID:   cmd.WorldID,
			VillageID: cmd.VillageID,
			Amount:    cost,
			Reason:    "research_started",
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
