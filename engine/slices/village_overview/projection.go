package village_overview

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"strconv"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

// ProjectionName names the projection that keeps this read model up to date.
const ProjectionName = "village_overview"

// ResourceFieldSlots is the number of resource field slots; the slots after
// them, up to MaxSlot, hold the village centre's buildings.
const (
	ResourceFieldSlots = 18
	MaxSlot            = 40
)

// Slot is one building site of a village.
type Slot struct {
	Type      support.BuildingType // 0 for an empty site
	Level     int
	Upgrading bool // a job for this slot is in the queue
}

// QueueItem is a building job in progress.
type QueueItem struct {
	QueueID      uuid.UUID
	Slot         int
	BuildingType support.BuildingType
	ToLevel      int
	EndTick      int64
}

// DemolitionJob is a demolition in progress.
type DemolitionJob struct {
	DemolitionID uuid.UUID
	Slot         int
	BuildingType support.BuildingType
	ToLevel      int
	EndTick      int64
}

// TrainingBatch is a batch of troops being trained.
type TrainingBatch struct {
	QueueID      uuid.UUID
	TroopType    support.TroopType
	Amount       int // units still to finish
	BuildingSlot int
	TicksPerUnit int64
	NextTick     int64 // when the next unit is done
	EndTick      int64 // when the last unit is done
}

// TrainOption is a unit the building on a slot can train, with what one
// costs and how many the stock allows.
type TrainOption struct {
	Type           support.TroopType
	Cost           support.Resources
	Upkeep         int
	SecondsPerUnit int // as scheduled, at the world's speed
	Max            int // what the stock pays for
}

// ResearchJob is the research in progress at the Academy.
type ResearchJob struct {
	TroopType support.TroopType
	EndTick   int64
}

// SmithyJob is the weapon or armour upgrade in progress at a smithy.
type SmithyJob struct {
	TroopType   support.TroopType
	UpgradeType support.SmithyUpgradeType
	ToLevel     int
	EndTick     int64
}

// ResearchOption is a unit the Academy may research, with its cost, time
// and what is still missing.
type ResearchOption struct {
	Type    support.TroopType
	Cost    support.Resources
	Seconds int
	Reason  string // empty when it can be started
}

// SmithyOption is a unit's next weapon or armour level at a smithy.
type SmithyOption struct {
	Type    support.TroopType
	Level   int // the level it has now
	Cost    support.Resources
	Seconds int
	Reason  string // empty when the upgrade can be started
}

// SettlerParty is a party of settlers on its way to found a village.
type SettlerParty struct {
	NewVillageID uuid.UUID
	Target       world.Coordinate
	ArrivalTick  int64
}

// TroopMovement is a party of troops on its way from or to the village.
type TroopMovement struct {
	MovementID    uuid.UUID
	FromVillageID uuid.UUID
	ToVillageID   uuid.UUID
	Troops        support.Troops
	MovementType  support.MovementType
	ArrivalTick   int64
	Returning     bool // survivors on their way home (outgoing only)
	travel        int64
}

// Reinforcement is a party of foreign troops stationed in the village.
type Reinforcement struct {
	MovementID    uuid.UUID
	FromVillageID uuid.UUID
	FromPlayerID  uuid.UUID
	Troops        support.Troops
}

// Shipment is a trade of merchants on its way, from or to the village.
type Shipment struct {
	TradeID       uuid.UUID
	FromVillageID uuid.UUID
	ToVillageID   uuid.UUID
	Resources     support.Resources
	MerchantCount int
	ArrivalTick   int64
	ReturnTick    int64 // when the merchants are home again
	Delivered     bool
}

// CelebrationJob is the celebration in progress at the Town Hall.
type CelebrationJob struct {
	CelebrationID uuid.UUID
	Type          support.CelebrationType
	EndTick       int64
}

// CelebrationOption is a celebration the Town Hall may hold, with its
// cost, time and why it cannot start.
type CelebrationOption struct {
	Type          support.CelebrationType
	Cost          support.Resources
	CulturePoints int64
	Seconds       int
	Reason        string
}

// Village is the village as dorf1 and dorf2 show it.
type Village struct {
	WorldID    uuid.UUID
	VillageID  uuid.UUID
	PlayerID   uuid.UUID
	Name       string
	Tribe      support.Tribe
	Coordinate world.Coordinate
	IsCapital  bool
	Speed      int // the world's speed multiplier

	Resources  support.Resources // wood, clay, iron, crop in stock
	Slots      [MaxSlot + 1]Slot // index = slot number; index 0 unused
	Queue      []QueueItem
	Demolition *DemolitionJob // at most one at a time

	Troops     map[support.TroopType]int // units at home
	Training   []TrainingBatch
	Researched map[support.TroopType]bool
	Research   *ResearchJob // at most one at a time

	WeaponLevels map[support.TroopType]int
	ArmorLevels  map[support.TroopType]int
	Smithy       map[support.SmithyUpgradeType]*SmithyJob // one per smithy

	ExpansionsUsed int            // parties of settlers sent to found villages
	Settlers       []SettlerParty // on their way

	Celebration *CelebrationJob // at most one at a time

	Outgoing []Shipment // trades sent from here, until the merchants are back
	Incoming []Shipment // trades on their way here

	TroopsOut      []TroopMovement // troops sent from here, until they are back
	TroopsIncoming []TroopMovement // troops on their way here
	Reinforcements []Reinforcement // foreign troops stationed here

	// CurrentTick is the world's tick as the read model last saw it.
	CurrentTick int64
}

// Production is the hourly production by resource, with the crop net of
// what the population eats, as the original client's getProd showed it.
func (v *Village) Production() support.Resources {
	rate := v.FieldProduction()
	rate[3] -= v.CropConsumption()
	return rate
}

// FieldProduction is the hourly output of the resource fields, raised by
// the processing buildings, at the world's speed, before anyone eats: the crop figure the resource bar
// shows next to the consumption.
func (v *Village) FieldProduction() support.Resources {
	var rate support.Resources
	for slot := 1; slot <= ResourceFieldSlots; slot++ {
		s := v.Slots[slot]
		prod := support.ResourceFieldProduction(s.Level)
		switch s.Type {
		case support.Woodcutter:
			rate[0] += prod
		case support.ClayPit:
			rate[1] += prod
		case support.IronMine:
			rate[2] += prod
		case support.Cropland:
			rate[3] += prod
		}
	}
	rate = support.ApplyProductionBonuses(rate, func(t support.BuildingType) float64 {
		return support.ProductionBonusPercent(t, v.TypeLevel(t))
	})
	for i := range rate {
		rate[i] *= int64(v.Speed)
	}
	return rate
}

// WarehouseCapacity is how much wood, clay and iron each the village stores.
func (v *Village) WarehouseCapacity() int64 {
	return v.capacity(support.Warehouse, support.GreatWarehouse)
}

// GranaryCapacity is how much crop the village stores.
func (v *Village) GranaryCapacity() int64 {
	return v.capacity(support.Granary, support.GreatGranary)
}

func (v *Village) capacity(types ...support.BuildingType) int64 {
	var total int64
	for slot := ResourceFieldSlots + 1; slot <= MaxSlot; slot++ {
		s := v.Slots[slot]
		for _, t := range types {
			if s.Type == t {
				total += support.StorageCapacity(s.Type, s.Level)
			}
		}
	}
	if total == 0 {
		return support.BaseStorageCapacity
	}
	return total
}

// Capacity is the storage capacity by resource, in the order of Resources.
func (v *Village) Capacity() support.Resources {
	w, g := v.WarehouseCapacity(), v.GranaryCapacity()
	return support.Resources{w, w, w, g}
}

// Population is how many people the village's buildings house; they eat
// that much crop per hour.
func (v *Village) Population() int {
	pop := 0
	for slot := 1; slot <= MaxSlot; slot++ {
		s := v.Slots[slot]
		if s.Type != 0 {
			pop += support.Population(s.Type, s.Level)
		}
	}
	return pop
}

// CropConsumption is the crop the village eats per hour: its population.
// Troop upkeep is not counted yet; no troop read model exists.
func (v *Village) CropConsumption() int64 {
	return int64(v.Population())
}

func (v *Village) clampToCapacity() {
	capacity := v.Capacity()
	for i := range v.Resources {
		if v.Resources[i] > capacity[i] {
			v.Resources[i] = capacity[i]
		}
		if v.Resources[i] < 0 {
			v.Resources[i] = 0
		}
	}
}

var (
	mu       sync.RWMutex
	villages = make(map[uuid.UUID]*Village)
	ticks    = make(map[uuid.UUID]int64) // world → current tick
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onVillageCreated),
		cqrs.OnEvent(p.onResourcesProduced),
		cqrs.OnEvent(p.onResourcesReceived),
		cqrs.OnEvent(p.onResourcesConsumed),
		cqrs.OnEvent(p.onBuildingQueued),
		cqrs.OnEvent(p.onBuildingCompleted),
		cqrs.OnEvent(p.onBuildingCancelled),
		cqrs.OnEvent(p.onBuildingDemolitionQueued),
		cqrs.OnEvent(p.onBuildingDemolished),
		cqrs.OnEvent(p.onBuildingDemolitionCancelled),
		cqrs.OnEvent(p.onTroopTrainingQueued),
		cqrs.OnEvent(p.onTroopTrainingCompleted),
		cqrs.OnEvent(p.onResearchStarted),
		cqrs.OnEvent(p.onResearchCompleted),
		cqrs.OnEvent(p.onTroopUpgradeStarted),
		cqrs.OnEvent(p.onTroopUpgradeCompleted),
		cqrs.OnEvent(p.onTroopsSent),
		cqrs.OnEvent(p.onVillageFounded),
		cqrs.OnEvent(p.onCelebrationStarted),
		cqrs.OnEvent(p.onCelebrationCompleted),
		cqrs.OnEvent(p.onMerchantsSent),
		cqrs.OnEvent(p.onMerchantsArrived),
		cqrs.OnEvent(p.onMerchantsReturned),
		cqrs.OnEvent(p.onTroopsReturned),
		cqrs.OnEvent(p.onTroopsKilled),
		cqrs.OnEvent(p.onReinforcementArrived),
		cqrs.OnEvent(p.onBattleResolved),
		cqrs.OnEvent(p.onResourcesRaided),
		cqrs.OnEvent(p.onWallDamaged),
		cqrs.OnEvent(p.onBuildingDestroyed),
		cqrs.OnEvent(p.onTick),
		cqrs.OnEvent(p.onWorldEnded),
	)
}

// NewProjection describes the projection for the runner, with the Reset the
// dashboard's rebuild needs.
func NewProjection() projection.Definition {
	processor := NewProjector()
	return projection.Definition{
		Name:       ProjectionName,
		Handler:    processor,
		EventTypes: processor.StreamFilter(),
		Reset:      Reset,
	}
}

// Reset empties the read model so the projection can be rebuilt from the log.
func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	villages = make(map[uuid.UUID]*Village)
	ticks = make(map[uuid.UUID]int64)
	return nil
}

func (p *projector) onVillageCreated(_ context.Context, event *events.VillageCreated) error {
	mu.Lock()
	defer mu.Unlock()
	v := &Village{
		WorldID:    event.WorldID,
		VillageID:  event.VillageID,
		PlayerID:   event.PlayerID,
		Name:       event.Name,
		Tribe:      event.Tribe,
		Coordinate: event.Coordinate,
		IsCapital:  event.IsCapital,
		Speed:      max(event.SpeedMultiplier, 1),
		// Legacy default: villages start with 750 of each resource.
		Resources:    support.Resources{750, 750, 750, 750},
		CurrentTick:  ticks[event.WorldID],
		Troops:       make(map[support.TroopType]int),
		Researched:   make(map[support.TroopType]bool),
		WeaponLevels: make(map[support.TroopType]int),
		ArmorLevels:  make(map[support.TroopType]int),
		Smithy:       make(map[support.SmithyUpgradeType]*SmithyJob),
	}
	for i, t := range event.ResourceFieldLayout {
		v.Slots[i+1] = Slot{Type: t}
	}
	villages[event.VillageID] = v
	return nil
}

func (p *projector) onResourcesProduced(_ context.Context, event *events.ResourcesProduced) error {
	return update(event.VillageID, func(v *Village) {
		for i := range v.Resources {
			v.Resources[i] += event.Amount[i]
		}
		v.clampToCapacity()
	})
}

func (p *projector) onResourcesReceived(_ context.Context, event *events.ResourcesReceived) error {
	return update(event.VillageID, func(v *Village) {
		for i := range v.Resources {
			v.Resources[i] += event.Amount[i]
		}
		v.clampToCapacity()
	})
}

func (p *projector) onResourcesConsumed(_ context.Context, event *events.ResourcesConsumed) error {
	return update(event.VillageID, func(v *Village) {
		for i := range v.Resources {
			v.Resources[i] -= event.Amount[i]
		}
		v.clampToCapacity()
	})
}

func (p *projector) onBuildingQueued(_ context.Context, event *events.BuildingQueued) error {
	return update(event.VillageID, func(v *Village) {
		if !validSlot(event.Slot) {
			return
		}
		v.Queue = append(v.Queue, QueueItem{
			QueueID:      event.QueueID,
			Slot:         event.Slot,
			BuildingType: event.BuildingType,
			ToLevel:      event.ToLevel,
			EndTick:      ticks[v.WorldID] + event.DurationTicks,
		})
		// A new building shows from the moment it is queued, at level 0.
		if v.Slots[event.Slot].Type == 0 {
			v.Slots[event.Slot].Type = event.BuildingType
		}
		v.Slots[event.Slot].Upgrading = true
	})
}

func (p *projector) onBuildingCompleted(_ context.Context, event *events.BuildingCompleted) error {
	return update(event.VillageID, func(v *Village) {
		if !validSlot(event.Slot) {
			return
		}
		v.removeFromQueue(event.QueueID)
		v.Slots[event.Slot] = Slot{Type: event.BuildingType, Level: event.NewLevel, Upgrading: v.inQueue(event.Slot)}
	})
}

func (p *projector) onBuildingCancelled(_ context.Context, event *events.BuildingCancelled) error {
	return update(event.VillageID, func(v *Village) {
		if !validSlot(event.Slot) {
			return
		}
		v.removeFromQueue(event.QueueID)
		v.Slots[event.Slot].Upgrading = v.inQueue(event.Slot)
		if event.WasNewBuilding && event.Slot > ResourceFieldSlots {
			v.Slots[event.Slot] = Slot{}
		}
	})
}

func (p *projector) onBuildingDemolitionQueued(_ context.Context, event *events.BuildingDemolitionQueued) error {
	return update(event.VillageID, func(v *Village) {
		v.Demolition = &DemolitionJob{
			DemolitionID: event.DemolitionID,
			Slot:         event.Slot,
			BuildingType: event.BuildingType,
			ToLevel:      event.ToLevel,
			EndTick:      ticks[v.WorldID] + event.DurationTicks,
		}
	})
}

func (p *projector) onBuildingDemolished(_ context.Context, event *events.BuildingDemolished) error {
	return update(event.VillageID, func(v *Village) {
		v.setLevel(event.Slot, event.BuildingType, event.ToLevel)
		if v.Demolition != nil && (v.Demolition.DemolitionID == event.DemolitionID || v.Demolition.Slot == event.Slot) {
			v.Demolition = nil
		}
	})
}

func (p *projector) onBuildingDemolitionCancelled(_ context.Context, event *events.BuildingDemolitionCancelled) error {
	return update(event.VillageID, func(v *Village) {
		if v.Demolition != nil && v.Demolition.DemolitionID == event.DemolitionID {
			v.Demolition = nil
		}
	})
}

func (p *projector) onTroopTrainingQueued(_ context.Context, event *events.TroopTrainingQueued) error {
	return update(event.VillageID, func(v *Village) {
		// The building trains batches in turn: this one starts when its
		// previous batch ends.
		start := ticks[v.WorldID]
		for _, b := range v.Training {
			if b.BuildingSlot == event.BuildingSlot && b.EndTick > start {
				start = b.EndTick
			}
		}
		v.Training = append(v.Training, TrainingBatch{
			QueueID:      event.QueueID,
			TroopType:    event.TroopType,
			Amount:       event.Amount,
			BuildingSlot: event.BuildingSlot,
			TicksPerUnit: event.DurationTicks,
			NextTick:     start + event.DurationTicks,
			EndTick:      start + event.DurationTicks*int64(event.Amount),
		})
	})
}

func (p *projector) onTroopTrainingCompleted(_ context.Context, event *events.TroopTrainingCompleted) error {
	return update(event.VillageID, func(v *Village) {
		v.Troops[event.TroopType] += event.Amount
		for i := range v.Training {
			b := &v.Training[i]
			if b.QueueID != event.QueueID {
				continue
			}
			b.Amount -= event.Amount
			b.NextTick += int64(event.Amount) * b.TicksPerUnit
			if b.Amount <= 0 {
				v.Training = append(v.Training[:i], v.Training[i+1:]...)
			}
			break
		}
	})
}

func (p *projector) onResearchStarted(_ context.Context, event *events.ResearchStarted) error {
	return update(event.VillageID, func(v *Village) {
		v.Research = &ResearchJob{TroopType: event.TroopType, EndTick: event.EndTick}
	})
}

func (p *projector) onResearchCompleted(_ context.Context, event *events.ResearchCompleted) error {
	return update(event.VillageID, func(v *Village) {
		v.Researched[event.TroopType] = true
		if v.Research != nil && v.Research.TroopType == event.TroopType {
			v.Research = nil
		}
	})
}

func (p *projector) onTroopUpgradeStarted(_ context.Context, event *events.TroopUpgradeStarted) error {
	return update(event.VillageID, func(v *Village) {
		v.Smithy[event.UpgradeType] = &SmithyJob{TroopType: event.TroopType, UpgradeType: event.UpgradeType, ToLevel: event.ToLevel, EndTick: event.EndTick}
	})
}

func (p *projector) onTroopUpgradeCompleted(_ context.Context, event *events.TroopUpgradeCompleted) error {
	return update(event.VillageID, func(v *Village) {
		if event.UpgradeType == support.ArmorUpgrade {
			v.ArmorLevels[event.TroopType] = event.NewLevel
		} else {
			v.WeaponLevels[event.TroopType] = event.NewLevel
		}
		if job := v.Smithy[event.UpgradeType]; job != nil && job.TroopType == event.TroopType {
			delete(v.Smithy, event.UpgradeType)
		}
	})
}

func (p *projector) onTroopsSent(_ context.Context, event *events.TroopsSent) error {
	movement := TroopMovement{MovementID: event.MovementID, FromVillageID: event.FromVillageID, ToVillageID: event.ToVillageID, Troops: event.Troops, MovementType: event.MovementType, ArrivalTick: event.ArrivalTick, travel: event.ArrivalTick - event.DepartureTick}
	err := update(event.FromVillageID, func(v *Village) {
		for t, n := range event.Troops {
			v.Troops[t] -= int(n)
		}
		switch event.MovementType {
		case support.MovementSettle:
			v.ExpansionsUsed++
			v.Settlers = append(v.Settlers, SettlerParty{NewVillageID: event.ToVillageID, Target: world.NewCoordinate(event.ToX, event.ToY), ArrivalTick: event.ArrivalTick})
		case support.MovementAttack, support.MovementRaid, support.MovementReinforce:
			v.TroopsOut = append(v.TroopsOut, movement)
		}
	})
	if err != nil {
		return err
	}
	switch event.MovementType {
	case support.MovementAttack, support.MovementRaid, support.MovementReinforce:
		return update(event.ToVillageID, func(v *Village) { v.TroopsIncoming = append(v.TroopsIncoming, movement) })
	}
	return nil
}

func (p *projector) onTroopsReturned(_ context.Context, event *events.TroopsReturned) error {
	return update(event.VillageID, func(v *Village) {
		for t, n := range event.Troops {
			v.Troops[t] += int(n)
		}
		v.TroopsOut = removeMovement(v.TroopsOut, event.MovementID)
	})
}

func (p *projector) onTroopsKilled(_ context.Context, event *events.TroopsKilled) error {
	return update(event.VillageID, func(v *Village) {
		for t, n := range event.Troops {
			v.Troops[t] -= int(n)
		}
	})
}

func (p *projector) onReinforcementArrived(_ context.Context, event *events.ReinforcementArrived) error {
	_ = update(event.FromVillageID, func(v *Village) { v.TroopsOut = removeMovement(v.TroopsOut, event.MovementID) })
	return update(event.ToVillageID, func(v *Village) {
		v.TroopsIncoming = removeMovement(v.TroopsIncoming, event.MovementID)
		v.Reinforcements = append(v.Reinforcements, Reinforcement{MovementID: event.MovementID, FromVillageID: event.FromVillageID, FromPlayerID: event.FromPlayerID, Troops: event.Troops})
	})
}

func (p *projector) onBattleResolved(_ context.Context, event *events.BattleResolved) error {
	_ = update(event.AttackerVillage, func(v *Village) {
		for i := range v.TroopsOut {
			if v.TroopsOut[i].MovementID == event.MovementID {
				alive := int64(0)
				for _, n := range event.AttackerTroopsAfter {
					alive += n
				}
				if alive == 0 {
					v.TroopsOut = removeMovement(v.TroopsOut, event.MovementID)
					return
				}
				v.TroopsOut[i].Returning = true
				v.TroopsOut[i].Troops = event.AttackerTroopsAfter
				v.TroopsOut[i].ArrivalTick = event.ResolvedTick + v.TroopsOut[i].travel
				return
			}
		}
	})
	return update(event.DefenderVillage, func(v *Village) {
		v.TroopsIncoming = removeMovement(v.TroopsIncoming, event.MovementID)
		kept := v.Reinforcements[:0]
		for _, r := range v.Reinforcements {
			if losses, ok := event.ReinforcementLosses[r.MovementID]; ok {
				left := int64(0)
				for t, n := range losses {
					r.Troops[t] -= n
				}
				for _, n := range r.Troops {
					left += n
				}
				if left <= 0 {
					continue
				}
			}
			kept = append(kept, r)
		}
		v.Reinforcements = kept
	})
}

func (p *projector) onResourcesRaided(_ context.Context, event *events.ResourcesRaided) error {
	return update(event.DefenderVillage, func(v *Village) {
		for i := range v.Resources {
			v.Resources[i] -= event.Amount[i]
		}
		v.clampToCapacity()
	})
}

func (p *projector) onWallDamaged(_ context.Context, event *events.WallDamaged) error {
	return update(event.VillageID, func(v *Village) {
		v.Slots[support.WallSlot].Level = event.NewLevel
		if event.NewLevel == 0 {
			v.Slots[support.WallSlot].Type = 0
		}
	})
}

func removeMovement(list []TroopMovement, id uuid.UUID) []TroopMovement {
	for i, m := range list {
		if m.MovementID == id {
			return append(list[:i], list[i+1:]...)
		}
	}
	return list
}

// TroopUpkeep is the crop per hour the troops at home and the stationed
// reinforcements eat.
func (v *Village) TroopUpkeep() int64 {
	troops := make(support.Troops)
	for t, n := range v.Troops {
		troops[t] = int64(n)
	}
	upkeep := support.TroopUpkeep(troops)
	for _, r := range v.Reinforcements {
		upkeep += support.TroopUpkeep(r.Troops)
	}
	return upkeep
}

func (p *projector) onVillageFounded(_ context.Context, event *events.VillageFounded) error {
	return update(event.SourceVillage, func(v *Village) {
		for i, party := range v.Settlers {
			if party.NewVillageID == event.VillageID {
				v.Settlers = append(v.Settlers[:i], v.Settlers[i+1:]...)
				return
			}
		}
	})
}

func (p *projector) onCelebrationStarted(_ context.Context, event *events.CelebrationStarted) error {
	return update(event.VillageID, func(v *Village) {
		v.Celebration = &CelebrationJob{CelebrationID: event.CelebrationID, Type: event.Type, EndTick: event.EndTick}
	})
}

func (p *projector) onCelebrationCompleted(_ context.Context, event *events.CelebrationCompleted) error {
	return update(event.VillageID, func(v *Village) {
		if v.Celebration != nil && v.Celebration.CelebrationID == event.CelebrationID {
			v.Celebration = nil
		}
	})
}

func (p *projector) onMerchantsSent(_ context.Context, event *events.MerchantsSent) error {
	shipment := Shipment{
		TradeID:       event.TradeID,
		FromVillageID: event.FromVillageID,
		ToVillageID:   event.ToVillageID,
		Resources:     event.Resources,
		MerchantCount: event.MerchantCount,
		ArrivalTick:   event.ArrivalTick,
		ReturnTick:    event.ArrivalTick + (event.ArrivalTick - event.DepartureTick),
	}
	_ = update(event.FromVillageID, func(v *Village) { v.Outgoing = append(v.Outgoing, shipment) })
	return update(event.ToVillageID, func(v *Village) { v.Incoming = append(v.Incoming, shipment) })
}

func (p *projector) onMerchantsArrived(_ context.Context, event *events.MerchantsArrived) error {
	_ = update(event.FromVillageID, func(v *Village) {
		for i := range v.Outgoing {
			if v.Outgoing[i].TradeID == event.TradeID {
				v.Outgoing[i].Delivered = true
			}
		}
	})
	return update(event.ToVillageID, func(v *Village) {
		for i, sh := range v.Incoming {
			if sh.TradeID == event.TradeID {
				v.Incoming = append(v.Incoming[:i], v.Incoming[i+1:]...)
				return
			}
		}
	})
}

func (p *projector) onMerchantsReturned(_ context.Context, event *events.MerchantsReturned) error {
	return update(event.VillageID, func(v *Village) {
		for i, sh := range v.Outgoing {
			if sh.TradeID == event.TradeID {
				v.Outgoing = append(v.Outgoing[:i], v.Outgoing[i+1:]...)
				return
			}
		}
	})
}

// Merchants is how many merchants the Marketplace has.
func (v *Village) Merchants() int { return support.Merchants(v.TypeLevel(support.Marketplace)) }

// MerchantsAvailable is how many merchants are at home.
func (v *Village) MerchantsAvailable() int {
	out := 0
	for _, sh := range v.Outgoing {
		out += sh.MerchantCount
	}
	return max(v.Merchants()-out, 0)
}

// MerchantCapacity is what one merchant carries here.
func (v *Village) MerchantCapacity() int64 {
	return support.MerchantCapacity(v.Tribe, v.TypeLevel(support.TradeOffice))
}

// CelebrationOptions lists the celebrations the Town Hall offers, as
// Templates/Build/24_1.tpl did: the small one, and from level 10 the great
// one, each with cost, culture points, duration at the Town Hall's level
// and why it cannot start.
func (v *Village) CelebrationOptions() []CelebrationOption {
	townHall := v.TypeLevel(support.TownHall)
	if townHall < 1 {
		return nil
	}
	var options []CelebrationOption
	for _, t := range []support.CelebrationType{support.SmallCelebration, support.GreatCelebration} {
		c, _ := support.CelebrationOf(t)
		if townHall < c.MinTownHall {
			continue
		}
		o := CelebrationOption{Type: t, Cost: c.Cost, CulturePoints: c.CulturePoints, Seconds: support.SecondsOf(support.TicksFor(support.CelebrationDuration(t, townHall), v.Speed))}
		switch {
		case v.Celebration != nil:
			o.Reason = "Celebration in progress"
		case !v.CanAfford(c.Cost):
			o.Reason = "Not enough resources"
		}
		options = append(options, o)
	}
	return options
}

// ExpansionSlots is how many villages the Residence or Palace allows.
func (v *Village) ExpansionSlots() int {
	slots := 0
	for slot := ResourceFieldSlots + 1; slot <= MaxSlot; slot++ {
		s := v.Slots[slot]
		slots += support.ExpansionSlots(s.Type, s.Level)
	}
	return slots
}

// SettlersAtHome is how many of the tribe's settlers are in the village.
func (v *Village) SettlersAtHome() int { return v.Troops[support.SettlerOf(v.Tribe)] }

// CulturePointsPerDay is what this village's buildings earn per day, at
// the world's speed.
func (v *Village) CulturePointsPerDay() int64 {
	var cp int64
	for slot := 1; slot <= MaxSlot; slot++ {
		if s := v.Slots[slot]; s.Type != 0 {
			cp += int64(support.CulturePointsPerDay(s.Type, s.Level))
		}
	}
	return cp * int64(max(v.Speed, 1))
}

// CanFound reports whether a party of settlers can leave now, given the
// player's culture points and villages, and otherwise why not, as
// found_village would refuse it.
func (v *Village) CanFound(culturePoints int64, villages int) (reason string, ok bool) {
	switch {
	case v.ExpansionsUsed >= v.ExpansionSlots():
		return "No expansion slot: the Residence allows a village at level 10 and another at 20, a Palace at 10, 15 and 20.", false
	case culturePoints < support.CulturePointsNeeded(villages+1, v.Speed):
		return "Not enough culture points.", false
	case v.SettlersAtHome() < support.SettlersPerVillage:
		return "Three settlers must be at home.", false
	}
	return "", true
}

// ResearchOptions lists what the Academy may research, as 22_1.tpl did:
// the tribe's units that need research and are not researched yet, with
// the cost, the time at the Academy's level and why it cannot start.
func (v *Village) ResearchOptions() []ResearchOption {
	academy := v.TypeLevel(support.Academy)
	if academy < 1 {
		return nil
	}
	var options []ResearchOption
	for t := support.Legionnaire; t <= support.GaulSettler; t++ {
		if support.TribeOf(t) != v.Tribe || support.IsBasicUnit(t) || v.Researched[t] {
			continue
		}
		req, ok := support.ResearchRequirementFor(t)
		if !ok {
			continue
		}
		cost, seconds, _ := support.ResearchCost(t)
		o := ResearchOption{Type: t, Cost: cost, Seconds: support.SecondsOf(support.TicksFor(seconds, v.Speed))}
		switch {
		case v.Research != nil && v.Research.TroopType == t:
			o.Reason = "Research in progress"
		case academy < req.AcademyLevel || v.TypeLevel(req.SecondaryBuilding) < req.SecondaryLevel:
			o.Reason = "Requires: Academy level " + strconv.Itoa(req.AcademyLevel)
			if req.SecondaryBuilding != 0 {
				o.Reason += ", " + req.SecondaryBuilding.Name() + " level " + strconv.Itoa(req.SecondaryLevel)
			}
		case v.Research != nil:
			o.Reason = "Research in progress"
		case !v.CanAfford(cost):
			o.Reason = "Not enough resources"
		}
		options = append(options, o)
	}
	return options
}

// SmithyOptions lists the units a smithy may improve, as 12_upgrades.tpl
// did: the tribe's researched units with an upgrade track, their level,
// the next level's cost and time at the smithy's level, and why the
// upgrade cannot start (max level, smithy too low, busy, resources).
func (v *Village) SmithyOptions(upgradeType support.SmithyUpgradeType) []SmithyOption {
	smithy, levels := support.Blacksmith, v.WeaponLevels
	if upgradeType == support.ArmorUpgrade {
		smithy, levels = support.Armoury, v.ArmorLevels
	}
	smithyLevel := v.TypeLevel(smithy)
	if smithyLevel < 1 {
		return nil
	}
	var options []SmithyOption
	for t := support.Legionnaire; t <= support.GaulSettler; t++ {
		if !v.CanTrain(t) {
			continue
		}
		level := levels[t]
		cost, seconds, ok := support.TroopUpgradeCost(t, level)
		if !ok && level < support.MaxTroopUpgradeLevel {
			continue // no upgrade track (settlers, chiefs)
		}
		o := SmithyOption{Type: t, Level: level, Cost: cost, Seconds: support.SecondsOf(support.TicksFor(seconds, v.Speed))}
		job := v.Smithy[upgradeType]
		switch {
		case level >= support.MaxTroopUpgradeLevel:
			o.Reason = "Maximum level"
		case job != nil:
			o.Reason = "Upgrade in progress"
		case smithyLevel <= level:
			o.Reason = "Upgrade the " + smithy.Name() + " first"
		case !v.CanAfford(cost):
			o.Reason = "Not enough resources"
		}
		options = append(options, o)
	}
	return options
}

// CanTrain reports whether the village may train t: its tribe's unit,
// researched unless it is the basic one.
func (v *Village) CanTrain(t support.TroopType) bool {
	return support.TribeOf(t) == v.Tribe && (support.IsBasicUnit(t) || v.Researched[t])
}

// TrainOptions lists the units the building on slot trains, as the
// original client's 19_train.tpl did: the tribe's units this building
// type trains and the village has researched, with the cost, upkeep, time
// per unit at the building's level and the most the stock pays for. Empty
// for a slot without a training building at level 1 or higher.
func (v *Village) TrainOptions(slot int) []TrainOption {
	if !validSlot(slot) {
		return nil
	}
	s := v.Slots[slot]
	if s.Type == 0 || s.Level < 1 {
		return nil
	}
	var options []TrainOption
	for t := support.Legionnaire; t <= support.GaulSettler; t++ {
		if !v.CanTrain(t) {
			continue
		}
		buildings, _ := support.UnitTrainingBuildings(t)
		trainsHere := false
		for _, b := range buildings {
			if b == s.Type {
				trainsHere = true
			}
		}
		if !trainsHere {
			continue
		}
		cost, _ := support.UnitCost(t)
		seconds, _ := support.TrainingTimePerUnit(t, s.Level)
		options = append(options, TrainOption{
			Type:           t,
			Cost:           cost,
			Upkeep:         t.Upkeep(),
			SecondsPerUnit: support.SecondsOf(support.TicksFor(int(seconds), v.Speed)),
			Max:            v.affordable(cost),
		})
	}
	return options
}

// affordable is how many of something costing cost the stock pays for.
func (v *Village) affordable(cost support.Resources) int {
	most := -1
	for i, c := range cost {
		if c <= 0 {
			continue
		}
		n := int(v.Resources[i] / c)
		if most < 0 || n < most {
			most = n
		}
	}
	return max(most, 0)
}

// TrainingAt lists the batches in training at the building on slot.
func (v *Village) TrainingAt(slot int) []TrainingBatch {
	var batches []TrainingBatch
	for _, b := range v.Training {
		if b.BuildingSlot == slot {
			batches = append(batches, b)
		}
	}
	return batches
}

// Demolishable lists the town slots a demolition may start on: a standing
// building that is not being upgraded, as Templates/Build/15_1.tpl listed
// them.
func (v *Village) Demolishable() []int {
	var slots []int
	for slot := ResourceFieldSlots + 1; slot <= MaxSlot; slot++ {
		if s := v.Slots[slot]; s.Type != 0 && s.Level >= 1 && !s.Upgrading {
			slots = append(slots, slot)
		}
	}
	return slots
}

func (p *projector) onBuildingDestroyed(_ context.Context, event *events.BuildingDestroyed) error {
	return update(event.VillageID, func(v *Village) {
		v.setLevel(event.Slot, event.BuildingType, event.ToLevel)
	})
}

func (p *projector) onTick(_ context.Context, event *events.Tick) error {
	mu.Lock()
	defer mu.Unlock()
	ticks[event.WorldID] = event.TickCount
	for _, v := range villages {
		if v.WorldID == event.WorldID {
			v.CurrentTick = event.TickCount
		}
	}
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	delete(ticks, event.WorldID)
	for id, v := range villages {
		if v.WorldID == event.WorldID {
			delete(villages, id)
		}
	}
	return nil
}

// setLevel lowers a slot to level, from a demolition or a catapult hit. A
// town building at level 0 is gone; a resource field stays, at level 0.
func (v *Village) setLevel(slot int, buildingType support.BuildingType, level int) {
	if !validSlot(slot) {
		return
	}
	s := &v.Slots[slot]
	s.Level = level
	if s.Type == 0 {
		s.Type = buildingType
	}
	if level == 0 && slot > ResourceFieldSlots {
		s.Type = 0
	}
}

func (v *Village) removeFromQueue(queueID uuid.UUID) {
	for i, item := range v.Queue {
		if item.QueueID == queueID {
			v.Queue = append(v.Queue[:i], v.Queue[i+1:]...)
			return
		}
	}
}

func (v *Village) inQueue(slot int) bool {
	for _, item := range v.Queue {
		if item.Slot == slot {
			return true
		}
	}
	return false
}

func update(villageID uuid.UUID, fn func(v *Village)) error {
	mu.Lock()
	defer mu.Unlock()
	if v, ok := villages[villageID]; ok {
		fn(v)
	}
	return nil
}

func validSlot(slot int) bool { return slot >= 1 && slot <= MaxSlot }

// QueueFull reports whether queue_building would refuse a job for slot:
// Romans have one job at a time per track (resource fields, buildings),
// the other tribes one job at a time in all.
func (v *Village) QueueFull(slot int) bool {
	fields, buildings := 0, 0
	for _, item := range v.Queue {
		if item.Slot <= ResourceFieldSlots {
			fields++
		} else {
			buildings++
		}
	}
	if v.Tribe == support.Roman {
		if slot <= ResourceFieldSlots {
			return fields >= 1
		}
		return buildings >= 1
	}
	return fields+buildings >= 1
}

// CanAfford reports whether the stock covers cost.
func (v *Village) CanAfford(cost support.Resources) bool {
	for i := range cost {
		if v.Resources[i] < cost[i] {
			return false
		}
	}
	return true
}

// TypeLevel is the highest level of buildingType in the village, for
// support.Constructible.
func (v *Village) TypeLevel(buildingType support.BuildingType) int {
	level := 0
	for slot := 1; slot <= MaxSlot; slot++ {
		if s := v.Slots[slot]; s.Type == buildingType && s.Level > level {
			level = s.Level
		}
	}
	return level
}

// HasType reports whether buildingType stands or is queued in the village.
func (v *Village) HasType(buildingType support.BuildingType) bool {
	for slot := 1; slot <= MaxSlot; slot++ {
		if v.Slots[slot].Type == buildingType {
			return true
		}
	}
	return false
}

// BuildOption is a town building as the build page of an empty site lists
// it: constructible now, or with what is still missing.
type BuildOption struct {
	Type    support.BuildingType
	Cost    support.Resources
	Seconds int      // the build time as scheduled: whole ticks, in seconds
	Missing []string // empty when it can be built on the slot now
}

// BuildOptions lists what may be constructed on the empty slot: first what
// can be built now, then what is missing requirements, as the original
// client's "available" and "soon available" lists did. Buildings this port
// cannot offer at all are left out.
func (v *Village) BuildOptions(slot int) (available, soon []BuildOption) {
	if !validSlot(slot) || slot <= ResourceFieldSlots || v.Slots[slot].Type != 0 {
		return nil, nil
	}
	for _, t := range support.TownBuildings() {
		if !support.FitsSlot(t, slot) {
			continue
		}
		missing, ok := support.Constructible(t, v, v.Tribe, v.IsCapital)
		if !ok && (len(missing) == 1 && (missing[0] == "not available" || missing[0] == "already built")) {
			continue
		}
		cost, _, _ := support.BuildingCost(t, 0)
		seconds, _ := support.BuildDuration(t, 0, v.TypeLevel(support.MainBuilding))
		o := BuildOption{Type: t, Cost: cost, Seconds: support.SecondsOf(support.TicksFor(seconds, v.Speed)), Missing: missing}
		if ok {
			available = append(available, o)
		} else {
			soon = append(soon, o)
		}
	}
	return available, soon
}
