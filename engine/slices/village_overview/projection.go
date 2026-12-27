package village_overview

import (
	"context"
	"cqrs-travian/engine/economy"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/plus_features"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"maps"
	"slices"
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
	ResourceFieldSlots = support.ResourceFieldSlots
	MaxSlot            = support.MaxSlot
)

// Slot is one building site of a village: the economy's, with the type
// (0 for an empty site) and the level. Whether a job for it is queued is
// Village.Upgrading.
type Slot = economy.Slot

// QueueItem is a building job in progress.
// QueuedPop is how many people the jobs in the queue bring when done.
func (v *Village) QueuedPop() int {
	pop := 0
	for _, q := range v.Queue {
		pop += support.Population(q.BuildingType, q.ToLevel) - support.Population(q.BuildingType, q.ToLevel-1)
	}
	return pop
}

// FeedsBuilding reports whether the crop feeds the people a level of
// buildingType adds on top of the queued jobs' (economy.Village.FeedsMore);
// cropland is never refused.
func (v *Village) FeedsBuilding(buildingType support.BuildingType, level int) bool {
	if buildingType == support.Cropland {
		return true
	}
	return v.FeedsMore(v.QueuedPop() + support.Population(buildingType, level) - support.Population(buildingType, level-1))
}

type QueueItem struct {
	QueueID      uuid.UUID
	Slot         int
	BuildingType support.BuildingType
	ToLevel      int
	EndTick      int64
	// Waiting is a job of the Plus waiting loop: it starts when the job
	// ahead is done ("(waiting loop)" in the list).
	Waiting bool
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

	// Locked is a unit whose buildings are not there yet: the Academy
	// lists it apart, under its Prerequisites, with every requirement and
	// the levels missing (22_<tribe>.tpl).
	Locked   bool
	Requires []Requirement
}

// Requirement is a building level something needs, and how many levels
// the village still lacks (0 when it is met).
type Requirement struct {
	Building support.BuildingType
	Level    int
	Missing  int
}

// SmithyOption is a unit's next weapon or armour level at a smithy.
type SmithyOption struct {
	Type    support.TroopType
	Level   int // the level it has now
	Cost    support.Resources
	Seconds int
	Reason  string // empty when the upgrade can be started
}

// SettlerParty is a party of settlers on its way to found a village, or,
// when its tile was taken, on its way back (Returning, due at ArrivalTick).
type SettlerParty struct {
	MovementID   uuid.UUID
	NewVillageID uuid.UUID
	Target       world.Coordinate
	ArrivalTick  int64
	Returning    bool
}

// TroopMovement is a party of troops on its way from or to the village.
type TroopMovement struct {
	MovementID    uuid.UUID
	FromVillageID uuid.UUID
	ToVillageID   uuid.UUID
	TargetIsOasis bool // ToVillageID is an unoccupied oasis
	Troops        support.Troops
	MovementType  support.MovementType
	ArrivalTick   int64
	DepartureTick int64             // when it left, for calling it back
	Returning     bool              // survivors on their way home (outgoing only)
	Resources     support.Resources // the bounty a returning party carries
	travel        int64

	// The catapult targets of an attack (legacy ctar1/ctar2).
	CatapultTarget  support.BuildingType
	CatapultTarget2 support.BuildingType
	TwoCatapultRows bool

	// Filled by the query from the villages the read model knows: where
	// the party comes from and goes to, for the Rally Point's tables
	// (Templates/Build/16_incomming.tpl, 16_walking.tpl).
	FromPlayerID   uuid.UUID
	FromTribe      support.Tribe
	FromName       string
	ToName         string
	FromCoordinate world.Coordinate
	ToCoordinate   world.Coordinate
	FromTileID     int
	ToTileID       int
}

// Reinforcement is a party of foreign troops stationed in the village.
type Reinforcement struct {
	MovementID    uuid.UUID
	FromVillageID uuid.UUID
	FromPlayerID  uuid.UUID
	Troops        support.Troops

	// Filled by the query: the sending village's name, tribe and tile.
	FromName   string
	FromTribe  support.Tribe
	FromTileID int
}

// StationedParty is a party of the village's own troops stationed in
// another village as its reinforcement ("Troops in other villages").
type StationedParty struct {
	MovementID  uuid.UUID
	ToVillageID uuid.UUID
	Troops      support.Troops

	// Filled by the query.
	ToName   string
	ToTileID int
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

// Village is the village as dorf1 and dorf2 show it. The embedded
// economy.Village holds what the pages' resource bar needs: the tribe and
// the world's speed, the building in each of the 40 slots (Slots, index =
// slot number, 0 unused), the troops at home (Troops) and the stationed
// reinforcements (Guests), and the balance as of the last balance- or
// rate-changing event; Rate() and Capacity() come from it.
//
// Resources is the stock at CurrentTick: the query settles the production
// since the last event into it, with the player's Plus bonus (Bonus,
// folded in from PlusAccountActivated), so it moves every second without
// any event. Inside the projection it is not maintained; use Stock(tick).
type Village struct {
	economy.Village

	WorldID    uuid.UUID
	VillageID  uuid.UUID
	PlayerID   uuid.UUID
	Name       string
	Coordinate world.Coordinate
	IsCapital  bool
	TileID     int // the village's map tile, for karte links (set by the query)

	Resources  support.Resources // wood, clay, iron, crop in stock at CurrentTick (set by the query)
	Plus       bool              // the owner's Plus account runs at CurrentTick (set by the query): the waiting loop
	Queue      []QueueItem
	Demolition *DemolitionJob // at most one at a time

	Training   []TrainingBatch
	Researched map[support.TroopType]bool
	Research   *ResearchJob // at most one at a time

	WeaponLevels map[support.TroopType]int
	ArmorLevels  map[support.TroopType]int
	Smithy       map[support.SmithyUpgradeType]*SmithyJob // one per smithy

	ExpansionsUsed int            // parties of settlers sent to found villages
	Settlers       []SettlerParty // on their way

	Celebration *CelebrationJob // at most one at a time

	Outgoing []Shipment        // trades sent from here, until the merchants are back
	Offers   map[uuid.UUID]int // open trade offers → the merchants they hold
	Incoming []Shipment        // trades on their way here

	TroopsOut      []TroopMovement  // troops sent from here, until they are back
	TroopsIncoming []TroopMovement  // troops on their way here
	Reinforcements []Reinforcement  // foreign troops stationed here
	Abroad         []StationedParty // own troops stationed in other villages

	// Loyalty is the village's loyalty as of LoyaltyTick (100 when
	// founded, 0 when conquered, lowered by chiefs); CurrentLoyalty
	// regenerates it to now.
	Loyalty     int
	LoyaltyTick int64

	// CurrentTick is the world's tick as the read model last saw it.
	CurrentTick int64
}

// CurrentLoyalty is the loyalty now: Loyalty regenerated since LoyaltyTick
// by the Residence or Palace (support.LoyaltyRegenerated), floored as the
// dorf1 header showed it ("Loyalty: 100%").
func (v *Village) CurrentLoyalty() int {
	level := max(v.TypeLevel(support.Residence), v.TypeLevel(support.Palace))
	return int(support.LoyaltyRegenerated(float64(v.Loyalty), level, v.CurrentTick-v.LoyaltyTick, v.Speed))
}

// RallyPointLevel is the level of the Rally Point, 0 without one.
func (v *Village) RallyPointLevel() int { return v.TypeLevel(support.RallyPoint) }

// Upgrading reports whether a job for slot is in the queue.
func (v *Village) Upgrading(slot int) bool { return v.inQueue(slot) }

// Catapults is how many catapults are at home.
func (v *Village) Catapults() int {
	n := 0
	for tt, c := range v.Troops {
		if support.IsCatapult(tt) {
			n += int(c)
		}
	}
	return n
}

// CatapultTargets is what the catapults may be aimed at, by the Rally
// Point's level (Units::procUnits); empty with a Brewery, which only
// allows random hits.
func (v *Village) CatapultTargets() []support.BuildingType {
	if v.Tribe == support.Teutons && v.TypeLevel(support.Brewery) > 0 {
		return nil
	}
	return support.CatapultTargets(v.RallyPointLevel())
}

// CanAimTwoRows reports whether the form offers a second catapult target:
// a Rally Point at 20 and at least 20 catapults.
func (v *Village) CanAimTwoRows() bool {
	return v.RallyPointLevel() >= support.RallyPointForTwoTargets && v.Catapults() >= support.CatapultsForTwoTargets
}

// Production is the hourly production by resource, with the crop net of
// what the population and the troops eat and the Plus bonus added, as the
// original client's getProd showed it: the economy's Rate.
func (v *Village) Production() support.Resources { return v.Rate() }

// WarehouseCapacity is how much wood, clay and iron each the village stores.
func (v *Village) WarehouseCapacity() int64 { return v.Capacity()[0] }

// GranaryCapacity is how much crop the village stores.
func (v *Village) GranaryCapacity() int64 { return v.Capacity()[3] }

// plusFeatures is what a player activated in the Plus menu: until which
// tick each feature runs, folded in from PlusAccountActivated so the
// query can settle the stock with the production bonus.
type plusFeatures struct {
	worldID uuid.UUID
	until   map[support.PlusFeature]int64
}

var (
	mu       sync.RWMutex
	villages = make(map[uuid.UUID]*Village)
	ticks    = make(map[uuid.UUID]int64) // world → current tick
	plus     = make(map[uuid.UUID]*plusFeatures)
	worlds   = make(map[uuid.UUID]*world.World) // world → its geometry, for tile ids
)

// bonusAt is the player's Plus production bonus per resource at tick, as
// plus_features.Features.ProductionBonus gives it.
func bonusAt(playerID uuid.UUID, tick int64) [4]int {
	p, ok := plus[playerID]
	if !ok {
		return [4]int{}
	}
	return plus_features.Features{Until: p.until, CurrentTick: tick}.ProductionBonus()
}

// plusAt reports whether the player's Plus account runs at tick.
func plusAt(playerID uuid.UUID, tick int64) bool {
	p, ok := plus[playerID]
	return ok && p.until[support.PlusAccount] > tick
}

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onWorldCreated),
		cqrs.OnEvent(p.onVillageCreated),
		cqrs.OnEvent(p.onVillageRenamed),
		cqrs.OnEvent(p.onTroopsTurnedBack),
		cqrs.OnEvent(p.onResourcesReceived),
		cqrs.OnEvent(p.onResourcesConsumed),
		cqrs.OnEvent(p.onBuildingQueued),
		cqrs.OnEvent(p.onBuildingRescheduled),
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
		cqrs.OnEvent(p.onSettlersTurnedBack),
		cqrs.OnEvent(p.onSpyMissionCompleted),
		cqrs.OnEvent(p.onVillageConquered),
		cqrs.OnEvent(p.onLoyaltyChanged),
		cqrs.OnEvent(p.onConquestCompleted),
		cqrs.OnEvent(p.onCelebrationStarted),
		cqrs.OnEvent(p.onCelebrationCompleted),
		cqrs.OnEvent(p.onMerchantsSent),
		cqrs.OnEvent(p.onTradeOfferCreated),
		cqrs.OnEvent(p.onTradeOfferAccepted),
		cqrs.OnEvent(p.onTradeOfferCancelled),
		cqrs.OnEvent(p.onMerchantsArrived),
		cqrs.OnEvent(p.onMerchantsReturned),
		cqrs.OnEvent(p.onTroopsReturned),
		cqrs.OnEvent(p.onTroopsKilled),
		cqrs.OnEvent(p.onReinforcementArrived),
		cqrs.OnEvent(p.onReinforcementRecalled),
		cqrs.OnEvent(p.onTroopsStarved),
		cqrs.OnEvent(p.onBattleResolved),
		cqrs.OnEvent(p.onResourcesRaided),
		cqrs.OnEvent(p.onWallDamaged),
		cqrs.OnEvent(p.onBuildingDestroyed),
		cqrs.OnEvent(p.onPlusAccountActivated),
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
	plus = make(map[uuid.UUID]*plusFeatures)
	worlds = make(map[uuid.UUID]*world.World)
	return nil
}

// onWorldCreated keeps the world's geometry, for the tile ids the Rally
// Point's map links need.
func (p *projector) onWorldCreated(_ context.Context, event *events.WorldCreated) error {
	mu.Lock()
	defer mu.Unlock()
	worlds[event.WorldID] = world.NewWorld(2*event.MapSize + 1)
	return nil
}

// onVillageCreated starts the village: the economy takes the layout, the
// starting stock and the creation tick from the event.
func (p *projector) onVillageCreated(_ context.Context, event *events.VillageCreated) error {
	mu.Lock()
	defer mu.Unlock()
	v := &Village{
		WorldID:      event.WorldID,
		VillageID:    event.VillageID,
		PlayerID:     event.PlayerID,
		Name:         event.Name,
		Coordinate:   event.Coordinate,
		IsCapital:    event.IsCapital,
		Loyalty:      support.StartingLoyalty,
		LoyaltyTick:  ticks[event.WorldID],
		CurrentTick:  ticks[event.WorldID],
		Researched:   make(map[support.TroopType]bool),
		WeaponLevels: make(map[support.TroopType]int),
		ArmorLevels:  make(map[support.TroopType]int),
		Smithy:       make(map[support.SmithyUpgradeType]*SmithyJob),
	}
	v.Apply(&cqrs.Envelope{Event: event})
	villages[event.VillageID] = v
	return nil
}

func (p *projector) onResourcesReceived(_ context.Context, event *events.ResourcesReceived) error {
	return apply(event.VillageID, event, nil)
}

func (p *projector) onResourcesConsumed(_ context.Context, event *events.ResourcesConsumed) error {
	return apply(event.VillageID, event, nil)
}

// onPlusAccountActivated keeps until when each of the player's Plus
// features runs, as plus_features does, for the production bonus.
func (p *projector) onPlusAccountActivated(_ context.Context, event *events.PlusAccountActivated) error {
	mu.Lock()
	defer mu.Unlock()
	f, ok := plus[event.PlayerID]
	if !ok {
		f = &plusFeatures{worldID: event.WorldID, until: make(map[support.PlusFeature]int64)}
		plus[event.PlayerID] = f
	}
	feature := event.Feature
	if feature == "" {
		feature = support.PlusAccount
	}
	f.until[feature] = event.ExpiresTick
	return nil
}

func (p *projector) onBuildingQueued(_ context.Context, event *events.BuildingQueued) error {
	return update(event.VillageID, func(v *Village) {
		if !validSlot(event.Slot) {
			return
		}
		start := event.StartTick
		if start == 0 {
			start = ticks[v.WorldID]
		}
		v.Queue = append(v.Queue, QueueItem{
			QueueID:      event.QueueID,
			Slot:         event.Slot,
			BuildingType: event.BuildingType,
			ToLevel:      event.ToLevel,
			EndTick:      start + event.DurationTicks,
			Waiting:      event.WaitsFor != uuid.Nil,
		})
		// A new building shows from the moment it is queued, at level 0.
		if v.Slots[event.Slot].Type == 0 {
			v.Slots[event.Slot].Type = event.BuildingType
		}
	})
}

// onBuildingRescheduled moves a waiting job up: the job ahead was
// cancelled.
func (p *projector) onBuildingRescheduled(_ context.Context, event *events.BuildingRescheduled) error {
	return update(event.VillageID, func(v *Village) {
		for i := range v.Queue {
			if v.Queue[i].QueueID == event.QueueID {
				v.Queue[i].ToLevel = event.ToLevel
				v.Queue[i].EndTick = event.StartTick + event.DurationTicks
				v.Queue[i].Waiting = false
			}
		}
	})
}

func (p *projector) onBuildingCompleted(_ context.Context, event *events.BuildingCompleted) error {
	return apply(event.VillageID, event, func(v *Village) {
		v.removeFromQueue(event.QueueID)
	})
}

func (p *projector) onBuildingCancelled(_ context.Context, event *events.BuildingCancelled) error {
	return update(event.VillageID, func(v *Village) {
		if !validSlot(event.Slot) {
			return
		}
		v.removeFromQueue(event.QueueID)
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
	return apply(event.VillageID, event, func(v *Village) {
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
	return apply(event.VillageID, event, func(v *Village) {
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
	movement := TroopMovement{MovementID: event.MovementID, FromVillageID: event.FromVillageID, ToVillageID: event.ToVillageID, TargetIsOasis: event.TargetIsOasis, ToCoordinate: world.NewCoordinate(event.ToX, event.ToY), Troops: event.Troops, MovementType: event.MovementType, ArrivalTick: event.ArrivalTick, DepartureTick: event.DepartureTick, travel: event.ArrivalTick - event.DepartureTick, CatapultTarget: event.CatapultTarget, CatapultTarget2: event.CatapultTarget2, TwoCatapultRows: event.TwoCatapultRows}
	err := apply(event.FromVillageID, event, func(v *Village) {
		movement.FromCoordinate = v.Coordinate
		switch event.MovementType {
		case support.MovementSettle:
			v.ExpansionsUsed++
			v.Settlers = append(v.Settlers, SettlerParty{MovementID: event.MovementID, NewVillageID: event.ToVillageID, Target: world.NewCoordinate(event.ToX, event.ToY), ArrivalTick: event.ArrivalTick})
		case support.MovementAttack, support.MovementRaid, support.MovementReinforce, support.MovementSpy:
			v.TroopsOut = append(v.TroopsOut, movement)
		}
	})
	if err != nil {
		return err
	}
	switch event.MovementType {
	case support.MovementAttack, support.MovementRaid, support.MovementReinforce, support.MovementSpy:
		return update(event.ToVillageID, func(v *Village) { v.TroopsIncoming = append(v.TroopsIncoming, movement) })
	}
	return nil
}

// onSettlersTurnedBack marks the party as returning; TroopsReturned puts
// the settlers back and frees the expansion slot.
func (p *projector) onSettlersTurnedBack(_ context.Context, event *events.SettlersTurnedBack) error {
	return update(event.VillageID, func(v *Village) {
		for i := range v.Settlers {
			if v.Settlers[i].MovementID == event.MovementID {
				v.Settlers[i].Returning = true
				v.Settlers[i].ArrivalTick = event.ArrivalTick
				return
			}
		}
	})
}

// onSpyMissionCompleted turns the scouting party round: the survivors
// come home after the same travel time, as battle survivors do.
func (p *projector) onSpyMissionCompleted(_ context.Context, event *events.SpyMissionCompleted) error {
	_ = update(event.AttackerVillage, func(v *Village) {
		for i := range v.TroopsOut {
			if v.TroopsOut[i].MovementID != event.MovementID {
				continue
			}
			survivors := make(support.Troops)
			for tt, n := range event.ScoutsSent {
				if left := n - event.ScoutsLost[tt]; left > 0 {
					survivors[tt] = left
				}
			}
			if len(survivors) == 0 {
				v.TroopsOut = removeMovement(v.TroopsOut, event.MovementID)
				return
			}
			v.TroopsOut[i].Returning = true
			v.TroopsOut[i].Troops = survivors
			v.TroopsOut[i].ArrivalTick = event.ResolvedTick + v.TroopsOut[i].travel
			return
		}
	})
	return update(event.DefenderVillage, func(v *Village) {
		v.TroopsIncoming = removeMovement(v.TroopsIncoming, event.MovementID)
	})
}

// onVillageConquered hands the village to its new owner: its own troops,
// training, research and smithy state are wiped and the loyalty starts at
// 0 (Automation::sendunitsComplete); the reinforcements stationed in it
// stay (the legacy only dropped the ones it had sent elsewhere), and the
// building losses follow as their own events.
func (p *projector) onVillageConquered(_ context.Context, event *events.VillageConquered) error {
	return apply(event.VillageID, event, func(v *Village) {
		v.PlayerID = event.NewOwnerID
		v.IsCapital = false
		v.Training = nil
		v.Research = nil
		v.Researched = make(map[support.TroopType]bool)
		v.WeaponLevels = make(map[support.TroopType]int)
		v.ArmorLevels = make(map[support.TroopType]int)
		v.Smithy = make(map[support.SmithyUpgradeType]*SmithyJob)
		v.Loyalty = 0
		v.LoyaltyTick = event.Tick
	})
}

func (p *projector) onLoyaltyChanged(_ context.Context, event *events.LoyaltyChanged) error {
	return update(event.VillageID, func(v *Village) {
		v.Loyalty = event.NewLoyalty
		v.LoyaltyTick = event.Tick
	})
}

// onConquestCompleted ends the attack on the attacker's side: the party
// stays in the taken village, and one expansion slot is used.
func (p *projector) onConquestCompleted(_ context.Context, event *events.ConquestCompleted) error {
	return update(event.VillageID, func(v *Village) {
		v.TroopsOut = removeMovement(v.TroopsOut, event.MovementID)
		v.ExpansionsUsed++
	})
}

func (p *projector) onTroopsReturned(_ context.Context, event *events.TroopsReturned) error {
	return apply(event.VillageID, event, func(v *Village) {
		v.TroopsOut = removeMovement(v.TroopsOut, event.MovementID)
		// Settlers back from a taken tile free their expansion slot.
		for i, party := range v.Settlers {
			if party.MovementID == event.MovementID {
				v.Settlers = append(v.Settlers[:i], v.Settlers[i+1:]...)
				v.ExpansionsUsed = max(v.ExpansionsUsed-1, 0)
				return
			}
		}
	})
}

// onTroopsStarved takes the starved off the village's own troops (the
// economy), its stationed parties and, for each party, its sender's
// troops abroad.
func (p *projector) onTroopsStarved(_ context.Context, event *events.TroopsStarved) error {
	return apply(event.VillageID, event, func(v *Village) {
		kept := v.Reinforcements[:0]
		for _, r := range v.Reinforcements {
			if dead, ok := event.Reinforcements[r.MovementID]; ok {
				r.Troops = maps.Clone(r.Troops)
				left := int64(0)
				for t, n := range dead {
					r.Troops[t] -= n
				}
				for t, n := range r.Troops {
					if n <= 0 {
						delete(r.Troops, t)
					}
					left += max(n, 0)
				}
				// The lock is held: villages is ours to read.
				if from, ok := villages[r.FromVillageID]; ok {
					from.Abroad = loseAbroad(from.Abroad, r.MovementID, dead)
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

func (p *projector) onTroopsKilled(_ context.Context, event *events.TroopsKilled) error {
	return apply(event.VillageID, event, nil)
}

func (p *projector) onReinforcementArrived(_ context.Context, event *events.ReinforcementArrived) error {
	_ = update(event.FromVillageID, func(v *Village) {
		v.TroopsOut = removeMovement(v.TroopsOut, event.MovementID)
		v.Abroad = append(v.Abroad, StationedParty{MovementID: event.MovementID, ToVillageID: event.ToVillageID, Troops: maps.Clone(event.Troops)})
	})
	return apply(event.ToVillageID, event, func(v *Village) {
		v.TroopsIncoming = removeMovement(v.TroopsIncoming, event.MovementID)
		v.Reinforcements = append(v.Reinforcements, Reinforcement{MovementID: event.MovementID, FromVillageID: event.FromVillageID, FromPlayerID: event.FromPlayerID, Troops: event.Troops})
	})
}

func (p *projector) onReinforcementRecalled(_ context.Context, event *events.ReinforcementRecalled) error {
	_ = update(event.FromVillageID, func(v *Village) {
		v.Abroad = loseAbroad(v.Abroad, event.MovementID, event.Troops)
		v.TroopsOut = append(v.TroopsOut, TroopMovement{MovementID: event.ReturnMovementID, FromVillageID: event.FromVillageID, ToVillageID: event.ToVillageID, FromCoordinate: v.Coordinate, Troops: maps.Clone(event.Troops), MovementType: support.MovementReinforce, ArrivalTick: event.ReturnTick, Returning: true})
	})
	return apply(event.ToVillageID, event, func(v *Village) {
		kept := v.Reinforcements[:0]
		for _, r := range v.Reinforcements {
			if r.MovementID == event.MovementID {
				r.Troops = maps.Clone(r.Troops)
				left := int64(0)
				for t, n := range event.Troops {
					r.Troops[t] -= n
				}
				for t, n := range r.Troops {
					if n <= 0 {
						delete(r.Troops, t)
					}
					left += max(n, 0)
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
				v.TroopsOut[i].Resources = event.ResourcesLooted
				v.TroopsOut[i].ArrivalTick = event.ResolvedTick + v.TroopsOut[i].travel
				return
			}
		}
	})
	return apply(event.DefenderVillage, event, func(v *Village) {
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
				// The sender's party abroad loses the same (the lock is
				// held: villages is ours to read).
				if from, ok := villages[r.FromVillageID]; ok {
					from.Abroad = loseAbroad(from.Abroad, r.MovementID, losses)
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

// loseAbroad takes losses off the party movement in list, dropping it
// when nothing is left.
func loseAbroad(list []StationedParty, movement uuid.UUID, losses support.Troops) []StationedParty {
	for i := range list {
		if list[i].MovementID != movement {
			continue
		}
		left := int64(0)
		for t, n := range losses {
			list[i].Troops[t] -= n
		}
		for t, n := range list[i].Troops {
			if n <= 0 {
				delete(list[i].Troops, t)
			}
			left += max(n, 0)
		}
		if left <= 0 {
			return append(list[:i], list[i+1:]...)
		}
		return list
	}
	return list
}

func (p *projector) onResourcesRaided(_ context.Context, event *events.ResourcesRaided) error {
	return apply(event.DefenderVillage, event, nil)
}

func (p *projector) onWallDamaged(_ context.Context, event *events.WallDamaged) error {
	return apply(event.VillageID, event, nil)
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
	return support.TroopUpkeep(v.Troops) + support.TroopUpkeep(v.Guests)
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

// onTradeOfferCreated holds the offer's merchants until it is accepted or
// cancelled, as Database::totalMerchantUsed counted them.
func (p *projector) onTradeOfferCreated(_ context.Context, event *events.TradeOfferCreated) error {
	return update(event.VillageID, func(v *Village) {
		if v.Offers == nil {
			v.Offers = make(map[uuid.UUID]int)
		}
		v.Offers[event.OfferID] = event.MerchantCount
	})
}

// onTradeOfferAccepted frees the offer's merchants: the MerchantsSent
// beside it puts them on the road.
func (p *projector) onTradeOfferAccepted(_ context.Context, event *events.TradeOfferAccepted) error {
	return update(event.OfferingVillage, func(v *Village) { delete(v.Offers, event.OfferID) })
}

func (p *projector) onTradeOfferCancelled(_ context.Context, event *events.TradeOfferCancelled) error {
	return update(event.VillageID, func(v *Village) { delete(v.Offers, event.OfferID) })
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

// MerchantsAvailable is how many merchants are at home and not held by an
// open trade offer.
func (v *Village) MerchantsAvailable() int {
	out := 0
	for _, sh := range v.Outgoing {
		out += sh.MerchantCount
	}
	for _, n := range v.Offers {
		out += n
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
func (v *Village) SettlersAtHome() int { return int(v.Troops[support.SettlerOf(v.Tribe)]) }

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
		// The unit in research shows only as such (isResearch).
		if v.Research != nil && v.Research.TroopType == t {
			continue
		}
		cost, seconds, _ := support.ResearchCost(t)
		o := ResearchOption{Type: t, Cost: cost, Seconds: support.SecondsOf(support.TicksFor(seconds, v.Speed))}
		o.Requires = append(o.Requires, Requirement{Building: support.Academy, Level: req.AcademyLevel, Missing: max(req.AcademyLevel-academy, 0)})
		if req.SecondaryBuilding != 0 {
			have := v.TypeLevel(req.SecondaryBuilding)
			o.Requires = append(o.Requires, Requirement{Building: req.SecondaryBuilding, Level: req.SecondaryLevel, Missing: max(req.SecondaryLevel-have, 0)})
			// The catapults and the chiefs name the other building first.
			if support.IsCatapult(t) || support.IsChief(t) {
				o.Requires[0], o.Requires[1] = o.Requires[1], o.Requires[0]
			}
		}
		switch {
		case academy < req.AcademyLevel || v.TypeLevel(req.SecondaryBuilding) < req.SecondaryLevel:
			o.Locked = true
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
	stock := v.Stock(v.CurrentTick)
	most := -1
	for i, c := range cost {
		if c <= 0 {
			continue
		}
		n := int(stock[i] / c)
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
		if s := v.Slots[slot]; s.Type != 0 && s.Level >= 1 && !v.Upgrading(slot) {
			slots = append(slots, slot)
		}
	}
	return slots
}

func (p *projector) onBuildingDestroyed(_ context.Context, event *events.BuildingDestroyed) error {
	return apply(event.VillageID, event, nil)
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
	for id, f := range plus {
		if f.worldID == event.WorldID {
			delete(plus, id)
		}
	}
	return nil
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

// apply lets the village's economy evolve event (the balance, the slots,
// the troops that eat), then runs fn for the rest of the read model.
func apply(villageID uuid.UUID, event cqrs.Event, fn func(v *Village)) error {
	return update(villageID, func(v *Village) {
		v.Apply(&cqrs.Envelope{Event: event})
		if fn != nil {
			fn(v)
		}
	})
}

func validSlot(slot int) bool { return slot >= 1 && slot <= MaxSlot }

// QueueFull reports whether the workers on slot's track are at work:
// Romans have one job at a time per track (resource fields, buildings),
// the other tribes one job at a time in all. A job in the waiting loop
// does not count; CanWait tells whether one more may wait.
func (v *Village) QueueFull(slot int) bool {
	fields, buildings := 0, 0
	for _, item := range v.Queue {
		if item.Waiting {
			continue
		}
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

// CanWait reports whether a job for slot, whose track is at work, may
// wait in the Plus waiting loop as queue_building takes it: with a
// running Plus account (or for the Wonder of the World), one waiting
// job per village.
func (v *Village) CanWait(slot int) bool {
	if !v.Plus && v.Slots[slot].Type != support.WonderOfTheWorld {
		return false
	}
	for _, item := range v.Queue {
		if item.Waiting {
			return false
		}
	}
	return true
}

// CanAfford reports whether the stock at CurrentTick covers cost.
func (v *Village) CanAfford(cost support.Resources) bool {
	return v.Village.CanAfford(cost, v.CurrentTick)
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
// client's "available" and "soon available" lists did. Buildings the
// village can never start as it stands (support.Blocked) are left out.
func (v *Village) BuildOptions(slot int) (available, soon []BuildOption) {
	if !validSlot(slot) || slot <= ResourceFieldSlots || v.Slots[slot].Type != 0 {
		return nil, nil
	}
	for _, t := range support.TownBuildings() {
		if !support.FitsSlot(t, slot) {
			continue
		}
		if support.Blocked(t, v, v.Tribe, v.IsCapital) {
			continue
		}
		missing, ok := support.Constructible(t, v, v.Tribe, v.IsCapital)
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

func (p *projector) onVillageRenamed(_ context.Context, event *events.VillageRenamed) error {
	return update(event.VillageID, func(v *Village) { v.Name = event.NewName })
}

// onTroopsTurnedBack turns a called-back party round in its village's
// list and takes it off the target's incoming ones.
func (p *projector) onTroopsTurnedBack(_ context.Context, event *events.TroopsTurnedBack) error {
	_ = update(event.VillageID, func(v *Village) {
		for i := range v.TroopsOut {
			if v.TroopsOut[i].MovementID == event.MovementID {
				v.TroopsOut[i].Returning = true
				v.TroopsOut[i].ArrivalTick = event.ReturnTick
			}
		}
	})
	return update(event.ToVillageID, func(v *Village) {
		v.TroopsIncoming = slices.DeleteFunc(v.TroopsIncoming, func(m TroopMovement) bool { return m.MovementID == event.MovementID })
	})
}
