package queue_building

import (
	"context"
	"cqrs-travian/engine/economy"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

const (
	minSlot = 1
	maxSlot = 40
	// resource field slots 1-18; building slots 19-40
	resourceFieldMaxSlot = 18
)

var (
	ErrVillageNotFound       = errors.New("village not found")
	ErrNotVillageOwner       = errors.New("player does not own this village")
	ErrInvalidSlot           = errors.New("slot must be between 1 and 40")
	ErrInvalidBuildingType   = errors.New("invalid building type")
	ErrInsufficientResources = errors.New("insufficient resources")
	ErrQueueFull             = errors.New("build queue is full for this track")
	ErrAlreadyMaxLevel       = errors.New("building is already at maximum level")
	ErrSlotOccupied          = errors.New("another building stands in this slot")
	ErrWrongSlot             = errors.New("this building cannot stand in this slot")
	ErrRequirementsNotMet    = errors.New("the village does not meet the building's requirements")
	ErrNotEnoughFood         = errors.New("not enough food: expand the cropland")
)

var _ cqrs.Command = (*Command)(nil)

// Command queues the construction or upgrade of Slot. CurrentTick is the
// world's tick, side-loaded by the caller: the stock is settled up to it
// before the cost is checked. ProductionBonus is the player's Plus
// production bonus per resource in percent, side-loaded from the
// village_overview (plus_features) read model like gold is elsewhere;
// Plus, whether the Plus account runs, opens the waiting loop.
type Command struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	PlayerID        uuid.UUID
	QueueID         uuid.UUID
	Slot            int                  // 1-40 field slot number
	BuildingType    support.BuildingType // type to construct/upgrade
	CurrentTick     int64
	ProductionBonus [4]int
	Plus            bool
}

func (c Command) CommandType() string { return "queue_building.Command" }

func (c Command) AggregateID() string {
	return c.VillageID.String()
}

type state struct {
	village        economy.Village // the stock and what produces it
	villageExists  bool
	playerID       uuid.UUID
	tribe          support.Tribe
	isCapital      bool
	speed          int                          // the world's speed multiplier
	buildingLevels map[int]int                  // slot -> current level (0 = unbuilt)
	slotTypes      map[int]support.BuildingType // slot -> what stands or is queued there (0 = empty)
	queued         map[uuid.UUID]job            // the jobs in the queue
}

// job is a job in the queue: its slot, when it is done, and the job it
// waits for in the waiting loop (uuid.Nil for none).
type job struct {
	slot     int
	endTick  int64
	waitsFor uuid.UUID
}

func initialState() state {
	return state{
		buildingLevels: make(map[int]int),
		slotTypes:      make(map[int]support.BuildingType),
		queued:         make(map[uuid.UUID]job),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	s.village.Apply(envelope)
	switch event := envelope.Event.(type) {
	case *events.VillageConquered:
		s.playerID = event.NewOwnerID
		s.tribe = event.Tribe
	case *events.VillageCreated:
		s.villageExists = true
		s.playerID = event.PlayerID
		s.tribe = event.Tribe
		s.isCapital = event.IsCapital
		s.speed = max(event.SpeedMultiplier, 1)
		for i, t := range event.ResourceFieldLayout {
			if t != 0 {
				s.slotTypes[i+1] = t
			}
		}
		return s

	case *events.BuildingQueued:
		s.slotTypes[event.Slot] = event.BuildingType
		s.queued[event.QueueID] = job{slot: event.Slot, endTick: event.StartTick + event.DurationTicks, waitsFor: event.WaitsFor}
		return s

	case *events.BuildingRescheduled:
		if j, ok := s.queued[event.QueueID]; ok {
			j.endTick, j.waitsFor = event.StartTick+event.DurationTicks, uuid.Nil
			s.queued[event.QueueID] = j
		}
		return s

	case *events.BuildingCompleted:
		// Also for buildings that were never queued, such as a new
		// village's Main Building.
		s.buildingLevels[event.Slot] = event.NewLevel
		s.slotTypes[event.Slot] = event.BuildingType
		delete(s.queued, event.QueueID)
		return s

	case *events.BuildingCancelled:
		if event.WasNewBuilding && event.Slot > resourceFieldMaxSlot {
			delete(s.slotTypes, event.Slot)
		}
		delete(s.queued, event.QueueID)
		return s

	case *events.BuildingDemolished:
		s.lower(event.Slot, event.ToLevel)
		return s

	case *events.BuildingDestroyed:
		s.lower(event.Slot, event.ToLevel)
		return s
	}

	return s
}

// lower records a slot brought down to level by a demolition or catapults;
// a town building at level 0 leaves the slot empty.
func (s *state) lower(slot, level int) {
	s.buildingLevels[slot] = level
	if level == 0 && slot > resourceFieldMaxSlot {
		delete(s.slotTypes, slot)
	}
}

// queuedPop is how many people the jobs in the queue bring when done:
// each job the level after the one before it on its slot.
func (s state) queuedPop() int {
	pop := 0
	perSlot := map[int]int{}
	for _, j := range s.queued {
		perSlot[j.slot]++
		pop += levelPop(s.slotTypes[j.slot], s.buildingLevels[j.slot]+perSlot[j.slot])
	}
	return pop
}

// queuedOn counts the jobs in the queue for slot: a job in the waiting
// loop on a slot already in the queue builds the level after (loopsame).
func (s state) queuedOn(slot int) int {
	n := 0
	for _, j := range s.queued {
		if j.slot == slot {
			n++
		}
	}
	return n
}

// waiting reports whether a job waits in the waiting loop (the village
// has one: Building's $this->plus).
func (s state) waiting() bool {
	for _, j := range s.queued {
		if j.waitsFor != uuid.Nil {
			return true
		}
	}
	return false
}

// ahead is the job a new job on slot would wait for in the waiting loop:
// for Romans the one of the same track, for the others the one in the
// queue (Building::upgradeBuilding).
func (s state) ahead(slot int, roman bool) (uuid.UUID, job) {
	for id, j := range s.queued {
		if !roman || (j.slot <= resourceFieldMaxSlot) == (slot <= resourceFieldMaxSlot) {
			return id, j
		}
	}
	return uuid.Nil, job{}
}

// levelPop is how many people level of buildingType adds.
func levelPop(buildingType support.BuildingType, level int) int {
	return support.Population(buildingType, level) - support.Population(buildingType, level-1)
}

// queuedPerTrack counts the jobs in the queue for the resource fields and
// for the buildings.
func (s state) queuedPerTrack() (fields, buildings int) {
	for _, j := range s.queued {
		if j.waitsFor != uuid.Nil {
			continue // in the waiting loop, not at work
		}
		if j.slot <= resourceFieldMaxSlot {
			fields++
		} else {
			buildings++
		}
	}
	return fields, buildings
}

// TypeLevel is the highest level of buildingType in the village, for
// support.Constructible.
func (s state) TypeLevel(buildingType support.BuildingType) int {
	level := 0
	for slot, t := range s.slotTypes {
		if t == buildingType && s.buildingLevels[slot] > level {
			level = s.buildingLevels[slot]
		}
	}
	return level
}

// HasType reports whether buildingType stands or is queued in the village.
func (s state) HasType(buildingType support.BuildingType) bool {
	for _, t := range s.slotTypes {
		if t == buildingType {
			return true
		}
	}
	return false
}

// checkSlot applies the slot rules of Building::canProcess: a slot keeps
// its type, fields stay on slots 1-18, the Rally Point stands on slot 39
// and the wall on slot 40 and nothing else does, and a new town building
// must be constructible.
func checkSlot(s state, cmd Command) error {
	if standing, ok := s.slotTypes[cmd.Slot]; ok {
		if standing != cmd.BuildingType {
			return ErrSlotOccupied
		}
		return nil
	}
	switch {
	case cmd.Slot <= resourceFieldMaxSlot:
		// An empty field slot only happens for villages created without
		// a layout; the field type is then fixed by the first build.
		if !support.IsResourceField(cmd.BuildingType) {
			return ErrWrongSlot
		}
		return nil
	case !support.FitsSlot(cmd.BuildingType, cmd.Slot):
		return ErrWrongSlot
	}
	if _, ok := support.Constructible(cmd.BuildingType, s, s.tribe, s.isCapital); !ok {
		return ErrRequirementsNotMet
	}
	return nil
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}

	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}

	if cmd.Slot < minSlot || cmd.Slot > maxSlot {
		return nil, ErrInvalidSlot
	}

	maxLevel := support.MaxLevel(cmd.BuildingType)
	if maxLevel == 0 {
		return nil, ErrInvalidBuildingType
	}

	if err := checkSlot(s, cmd); err != nil {
		return nil, err
	}

	// A job on a slot already in the queue builds the level after.
	currentLevel := s.buildingLevels[cmd.Slot] + s.queuedOn(cmd.Slot)
	if currentLevel >= maxLevel {
		return nil, ErrAlreadyMaxLevel
	}

	cost, _, ok := support.BuildingCost(cmd.BuildingType, currentLevel)
	if !ok {
		return nil, ErrInvalidBuildingType
	}
	// The Main Building's master builders set the pace; the job is
	// scheduled in whole ticks at the world's speed.
	durationSecs, _ := support.BuildDuration(cmd.BuildingType, currentLevel, s.TypeLevel(support.MainBuilding))

	// Check queue capacity: Romans have separate queues per track. A
	// full track takes one more job in the waiting loop with a running
	// Plus account (or for the Wonder of the World), one per village: it
	// starts when the job ahead is done.
	startTick, waitsFor := cmd.CurrentTick, uuid.Nil
	fields, buildings := s.queuedPerTrack()
	roman := s.tribe == support.Roman
	full := fields+buildings >= 1
	if roman {
		full = (cmd.Slot <= resourceFieldMaxSlot && fields >= 1) || (cmd.Slot > resourceFieldMaxSlot && buildings >= 1)
	}
	if full {
		if !(cmd.Plus || cmd.BuildingType == support.WonderOfTheWorld) || s.waiting() {
			return nil, ErrQueueFull
		}
		id, j := s.ahead(cmd.Slot, roman)
		startTick, waitsFor = max(j.endTick, cmd.CurrentTick), id
	}

	// The stock as of now, the production since the last event settled
	// with the player's Plus bonus (wood=0, clay=1, iron=2, crop=3).
	s.village.Bonus = cmd.ProductionBonus

	// The crop must feed the people the queued jobs and this level bring,
	// unless it is cropland that is built.
	if cmd.BuildingType != support.Cropland && !s.village.FeedsMore(s.queuedPop()+levelPop(cmd.BuildingType, currentLevel+1)) {
		return nil, ErrNotEnoughFood
	}
	if !s.village.CanAfford(cost, cmd.CurrentTick) {
		return nil, ErrInsufficientResources
	}

	return []cqrs.Event{
		&events.BuildingQueued{
			WorldID:       cmd.WorldID,
			VillageID:     cmd.VillageID,
			QueueID:       cmd.QueueID,
			BuildingType:  cmd.BuildingType,
			Slot:          cmd.Slot,
			FromLevel:     currentLevel,
			ToLevel:       currentLevel + 1,
			Cost:          cost,
			DurationTicks: support.TicksFor(durationSecs, s.speed),
			StartTick:     startTick,
			WaitsFor:      waitsFor,
		},
		&events.ResourcesConsumed{
			WorldID:   cmd.WorldID,
			VillageID: cmd.VillageID,
			Amount:    cost,
			Reason:    "building_queued",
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
