package queue_building

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	testWorldID   = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	testVillageID = uuid.MustParse("00000000-0000-0000-0000-000000000002")
	testPlayerID  = uuid.MustParse("00000000-0000-0000-0000-000000000003")
	otherPlayerID = uuid.MustParse("00000000-0000-0000-0000-000000000004")
)

// villageCreatedEvent returns a VillageCreated event for a given tribe,
// with the 4-4-4-6 fields, whose crop feeds the first buildings.
func villageCreatedEvent(tribe support.Tribe) *events.VillageCreated {
	return &events.VillageCreated{
		WorldID:             testWorldID,
		VillageID:           testVillageID,
		PlayerID:            testPlayerID,
		Tribe:               tribe,
		ResourceFieldLayout: support.ResourceFieldLayout(3),
	}
}

// applyEvents builds a state by evolving the initial state through given events.
func applyEvents(evts ...cqrs.Event) state {
	s := initialState()
	for _, e := range evts {
		s = evolve(s, &cqrs.Envelope{Event: e})
	}
	return s
}

func TestQueueBuilding_HappyPath_ResourceField(t *testing.T) {
	s := applyEvents(villageCreatedEvent(support.Gual))
	// Woodcutter (type 1) in slot 1, current level 0 → upgrade to level 1
	// Cost at level 0→1: wood=40, clay=100, iron=50, crop=60 (from buidata.php)
	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         1,
		BuildingType: support.Woodcutter,
	}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(evts) != 2 {
		t.Fatalf("expected 2 events, got %d", len(evts))
	}

	queued, ok := evts[0].(*events.BuildingQueued)
	if !ok {
		t.Fatalf("expected BuildingQueued, got %T", evts[0])
	}
	if queued.Slot != 1 {
		t.Errorf("expected slot 1, got %d", queued.Slot)
	}
	if queued.FromLevel != 0 || queued.ToLevel != 1 {
		t.Errorf("expected level 0→1, got %d→%d", queued.FromLevel, queued.ToLevel)
	}
	if queued.Cost[0] != 40 {
		t.Errorf("expected wood cost 40, got %d", queued.Cost[0])
	}

	if _, ok := evts[1].(*events.ResourcesConsumed); !ok {
		t.Fatalf("expected ResourcesConsumed, got %T", evts[1])
	}
}

func TestQueueBuilding_HappyPath_RomanDualQueue(t *testing.T) {
	// Romans can have 1 resource field job AND 1 building job simultaneously
	s := applyEvents(
		villageCreatedEvent(support.Roman),
		// Woodcutter slot 1 already in queue
		&events.BuildingQueued{
			WorldID:      testWorldID,
			VillageID:    testVillageID,
			Slot:         1,
			BuildingType: support.Woodcutter,
			FromLevel:    0,
			ToLevel:      1,
		},
	)

	// Now queue a building (slot 25 = MainBuilding)
	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         25,
		BuildingType: support.MainBuilding,
	}

	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("Roman should allow building queue while resource queue is occupied: %v", err)
	}
	if len(evts) != 2 {
		t.Fatalf("expected 2 events, got %d", len(evts))
	}
}

func TestQueueBuilding_Guard_VillageNotFound(t *testing.T) {
	s := initialState() // no VillageCreated

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         1,
		BuildingType: support.Woodcutter,
	}

	_, err := decide(s, cmd)
	if err != ErrVillageNotFound {
		t.Fatalf("expected ErrVillageNotFound, got %v", err)
	}
}

func TestQueueBuilding_Guard_NotVillageOwner(t *testing.T) {
	s := applyEvents(villageCreatedEvent(support.Gual))

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     otherPlayerID, // wrong player
		Slot:         1,
		BuildingType: support.Woodcutter,
	}

	_, err := decide(s, cmd)
	if err != ErrNotVillageOwner {
		t.Fatalf("expected ErrNotVillageOwner, got %v", err)
	}
}

func TestQueueBuilding_Guard_InvalidSlot(t *testing.T) {
	s := applyEvents(villageCreatedEvent(support.Gual))

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         0, // invalid
		BuildingType: support.Woodcutter,
	}

	_, err := decide(s, cmd)
	if err != ErrInvalidSlot {
		t.Fatalf("expected ErrInvalidSlot, got %v", err)
	}
}

func TestQueueBuilding_Guard_InvalidBuildingType(t *testing.T) {
	s := applyEvents(villageCreatedEvent(support.Gual))

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         1,
		BuildingType: support.BuildingType(999), // unknown type
	}

	_, err := decide(s, cmd)
	if err != ErrInvalidBuildingType {
		t.Fatalf("expected ErrInvalidBuildingType, got %v", err)
	}
}

func TestQueueBuilding_Guard_AlreadyMaxLevel(t *testing.T) {
	// Woodcutter max level is 20; set it to 20 via BuildingCompleted
	s := applyEvents(
		villageCreatedEvent(support.Gual),
		&events.BuildingCompleted{
			WorldID:      testWorldID,
			VillageID:    testVillageID,
			Slot:         1,
			BuildingType: support.Woodcutter,
			NewLevel:     20,
		},
	)

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         1,
		BuildingType: support.Woodcutter,
	}

	_, err := decide(s, cmd)
	if err != ErrAlreadyMaxLevel {
		t.Fatalf("expected ErrAlreadyMaxLevel, got %v", err)
	}
}

func TestQueueBuilding_Guard_QueueFull_NonRoman(t *testing.T) {
	s := applyEvents(
		villageCreatedEvent(support.Gual),
		// One job already in queue
		&events.BuildingQueued{
			WorldID:      testWorldID,
			VillageID:    testVillageID,
			Slot:         1,
			BuildingType: support.Woodcutter,
			FromLevel:    0,
			ToLevel:      1,
		},
	)

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         2, // try to queue another field
		BuildingType: support.ResourceFieldLayout(3)[1],
	}

	_, err := decide(s, cmd)
	if err != ErrQueueFull {
		t.Fatalf("expected ErrQueueFull, got %v", err)
	}
}

func TestQueueBuilding_Guard_QueueFull_Roman_ResourceTrack(t *testing.T) {
	s := applyEvents(
		villageCreatedEvent(support.Roman),
		&events.BuildingQueued{
			WorldID:      testWorldID,
			VillageID:    testVillageID,
			Slot:         1,
			BuildingType: support.Woodcutter,
			FromLevel:    0,
			ToLevel:      1,
		},
	)

	// Try to queue another resource field — Roman resource track is full
	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         2,
		BuildingType: support.ResourceFieldLayout(3)[1],
	}

	_, err := decide(s, cmd)
	if err != ErrQueueFull {
		t.Fatalf("expected ErrQueueFull for Roman resource track, got %v", err)
	}
}

func TestQueueBuilding_Guard_InsufficientResources(t *testing.T) {
	s := applyEvents(villageCreatedEvent(support.Gual))
	// Drain all resources
	s = evolve(s, &cqrs.Envelope{Event: &events.ResourcesConsumed{
		WorldID:   testWorldID,
		VillageID: testVillageID,
		Amount:    support.Resources{750, 750, 750, 750},
	}})

	cmd := Command{
		WorldID:      testWorldID,
		VillageID:    testVillageID,
		PlayerID:     testPlayerID,
		Slot:         1,
		BuildingType: support.Woodcutter,
	}

	_, err := decide(s, cmd)
	if err != ErrInsufficientResources {
		t.Fatalf("expected ErrInsufficientResources, got %v", err)
	}
}

func TestQueueBuilding_NewConstruction(t *testing.T) {
	village := villageCreatedEvent(support.Roman)
	village.IsCapital = true
	village.ResourceFieldLayout = support.ResourceFieldLayout(3)
	mainBuilt := &events.BuildingCompleted{WorldID: testWorldID, VillageID: testVillageID, QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, NewLevel: 3}
	rallyBuilt := &events.BuildingCompleted{WorldID: testWorldID, VillageID: testVillageID, QueueID: uuid.New(), BuildingType: support.RallyPoint, Slot: 39, NewLevel: 1}

	tests := []struct {
		name   string
		events []cqrs.Event
		slot   int
		typ    support.BuildingType
		err    error
	}{
		{"main building on an empty site", nil, 26, support.MainBuilding, nil},
		{"barracks without a rally point", []cqrs.Event{mainBuilt}, 20, support.Barracks, ErrRequirementsNotMet},
		{"barracks with its needs", []cqrs.Event{mainBuilt, rallyBuilt}, 20, support.Barracks, nil},
		{"second main building", []cqrs.Event{mainBuilt}, 20, support.MainBuilding, ErrRequirementsNotMet},
		{"rally point outside slot 39", nil, 20, support.RallyPoint, ErrWrongSlot},
		{"cranny on slot 39", nil, 39, support.Cranny, ErrWrongSlot},
		{"a cranny on the wall slot", nil, 40, support.Cranny, ErrWrongSlot},
		{"the tribe's wall on the wall slot", nil, 40, support.CityWall, nil},
		{"another tribe's wall", nil, 40, support.Palisade, ErrRequirementsNotMet},
		{"a wall in the village centre", nil, 20, support.CityWall, ErrWrongSlot},
		{"a field in the village centre", nil, 20, support.Woodcutter, ErrWrongSlot},
		{"another type on an occupied slot", []cqrs.Event{mainBuilt}, 26, support.Cranny, ErrSlotOccupied},
		{"another type on a field", nil, 1, support.ClayPit, ErrSlotOccupied},
		{"upgrade of what stands there", []cqrs.Event{mainBuilt}, 26, support.MainBuilding, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := applyEvents(append([]cqrs.Event{village}, tt.events...)...)
			s.village.Balance = support.Resources{10000, 10000, 10000, 10000}
			_, err := decide(s, Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: uuid.New(), Slot: tt.slot, BuildingType: tt.typ})
			if err != tt.err {
				t.Fatalf("decide = %v, want %v", err, tt.err)
			}
		})
	}
}

func TestQueueBuilding_QueuedBuildingCountsAsBuilt(t *testing.T) {
	village := villageCreatedEvent(support.Gual)
	s := applyEvents(village, &events.BuildingQueued{WorldID: testWorldID, VillageID: testVillageID, QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, ToLevel: 1})
	s.village.Balance = support.Resources{10000, 10000, 10000, 10000}
	s.queued = map[uuid.UUID]job{} // isolate the requirement check from the queue limit
	if _, err := decide(s, Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: uuid.New(), Slot: 20, BuildingType: support.MainBuilding}); err != ErrRequirementsNotMet {
		t.Fatalf("decide = %v, want ErrRequirementsNotMet for a second main building while one is queued", err)
	}
}

func TestQueueBuilding_DurationInTicksFromMainBuilding(t *testing.T) {
	village := villageCreatedEvent(support.Gual)
	village.ResourceFieldLayout = support.ResourceFieldLayout(3)
	queue := func(s state) *events.BuildingQueued {
		s.village.Balance = support.Resources{10000, 10000, 10000, 10000}
		evs, err := decide(s, Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: uuid.New(), Slot: 1, BuildingType: support.Woodcutter})
		if err != nil {
			t.Fatal(err)
		}
		return evs[0].(*events.BuildingQueued)
	}
	// Woodcutter level 1 takes 260s; without a Main Building five times as
	// long (1300s), still one tick; with a Main Building the table time.
	if got := queue(applyEvents(village)).DurationTicks; got != support.TicksFor(1300, 1) {
		t.Errorf("DurationTicks without Main Building = %d, want %d", got, support.TicksFor(1300, 1))
	}
	mainBuilt := &events.BuildingCompleted{WorldID: testWorldID, VillageID: testVillageID, QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, NewLevel: 1}
	if got := queue(applyEvents(village, mainBuilt)).DurationTicks; got != support.TicksFor(260, 1) {
		t.Errorf("DurationTicks with Main Building = %d, want %d", got, support.TicksFor(260, 1))
	}
	// At 3x speed the same job takes a third of the ticks.
	fast := villageCreatedEvent(support.Gual)
	fast.ResourceFieldLayout = support.ResourceFieldLayout(3)
	fast.SpeedMultiplier = 3
	if got := queue(applyEvents(fast, mainBuilt)).DurationTicks; got != 87 {
		t.Errorf("DurationTicks at 3x = %d, want 87", got)
	}
}

// The stock is settled to the command's tick: what the fields grew since
// the last event counts, with the player's Plus bonus.
func TestQueueBuilding_StockSettlesToTheCommandTick(t *testing.T) {
	village := villageCreatedEvent(support.Gual)
	village.ResourceFieldLayout = support.ResourceFieldLayout(3) // 8/8/8/12 per hour
	// 32 wood left: the Woodcutter's 40 is there after an hour, not after half of one.
	s := applyEvents(village, &events.ResourcesConsumed{WorldID: testWorldID, VillageID: testVillageID, Amount: support.Resources{718, 0, 0, 0}})
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: uuid.New(), Slot: 1, BuildingType: support.Woodcutter, CurrentTick: 1800}
	if _, err := decide(s, cmd); err != ErrInsufficientResources {
		t.Fatalf("after half an hour: %v", err)
	}
	cmd.CurrentTick = 3600
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatalf("after an hour: %v", err)
	}
	if consumed := evts[1].(*events.ResourcesConsumed); consumed.Tick != 3600 {
		t.Errorf("ResourcesConsumed.Tick = %d, want 3600", consumed.Tick)
	}
	// With the Plus bonus wood grows 10 an hour: 48 minutes are enough.
	cmd.CurrentTick = 2880
	if _, err := decide(s, cmd); err != ErrInsufficientResources {
		t.Errorf("without the bonus after 48 minutes: %v", err)
	}
	cmd.ProductionBonus = [4]int{25, 0, 0, 0}
	if _, err := decide(s, cmd); err != nil {
		t.Errorf("with the bonus after 48 minutes: %v", err)
	}
}

// The crop must feed the people a building brings (Building::canBuild code
// 4): with the six croplands at level 0 growing 12 an hour, a village
// housing 10 refuses a Woodcutter (2 more), and so with a level queued
// whose people count already. Cropland is never refused.
func TestQueueBuilding_Guard_NotEnoughFood(t *testing.T) {
	housing := func(evts ...cqrs.Event) state {
		all := []cqrs.Event{villageCreatedEvent(support.Roman),
			// a Main Building at 4 houses 2+1+1+1 = 5, a Warehouse at 3 houses 1+1+1 = 3
			&events.BuildingCompleted{WorldID: testWorldID, VillageID: testVillageID, QueueID: uuid.New(), BuildingType: support.MainBuilding, Slot: 26, NewLevel: 4},
			&events.BuildingCompleted{WorldID: testWorldID, VillageID: testVillageID, QueueID: uuid.New(), BuildingType: support.Warehouse, Slot: 19, NewLevel: 3},
		}
		return applyEvents(append(all, evts...)...)
	}
	field := func(slot int, t support.BuildingType) Command {
		return Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: uuid.New(), Slot: slot, BuildingType: t}
	}
	s := housing()
	if crop := s.village.FieldProduction()[3]; crop != 12 || s.village.Population() != 8 {
		t.Fatalf("crop %d, population %d", crop, s.village.Population())
	}
	// 12 - 8 - 2 = 2 left: a Woodcutter is fed.
	if _, err := decide(s, field(1, support.Woodcutter)); err != nil {
		t.Fatalf("woodcutter with 2 to spare: %v", err)
	}
	// With the Woodcutter's 2 queued, the Main Building's level 5 (1 more)
	// leaves 12 - 8 - 2 - 1 = 1: refused.
	s = housing(&events.BuildingQueued{WorldID: testWorldID, VillageID: testVillageID, QueueID: uuid.New(), Slot: 1, BuildingType: support.Woodcutter, FromLevel: 0, ToLevel: 1})
	if _, err := decide(s, field(26, support.MainBuilding)); err != ErrNotEnoughFood {
		t.Fatalf("main building on 1 to spare: %v", err)
	}
	// Cropland goes ahead: it is the remedy.
	s = housing(&events.BuildingCompleted{WorldID: testWorldID, VillageID: testVillageID, QueueID: uuid.New(), BuildingType: support.Granary, Slot: 20, NewLevel: 3})
	if _, err := decide(s, field(1, support.Woodcutter)); err != ErrNotEnoughFood {
		t.Fatalf("woodcutter on 1 to spare: %v", err)
	}
	if _, err := decide(s, field(2, support.Cropland)); err != nil {
		t.Fatalf("cropland: %v", err)
	}
}

// The Plus waiting loop (Building::canBuild code 9, upgradeBuilding): a
// full track takes one more job with Plus, which starts when the job
// ahead is done; on the same slot it builds the level after; one per
// village.
func TestQueueBuilding_WaitingLoop(t *testing.T) {
	first := uuid.New()
	s := applyEvents(
		villageCreatedEvent(support.Gual),
		&events.BuildingQueued{WorldID: testWorldID, VillageID: testVillageID, QueueID: first, Slot: 1, BuildingType: support.Woodcutter, FromLevel: 0, ToLevel: 1, StartTick: 100, DurationTicks: 50},
	)
	s.village.Balance = support.Resources{10000, 10000, 10000, 10000}
	s.village.Exists = true
	cmd := Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: uuid.New(), Slot: 1, BuildingType: support.Woodcutter, CurrentTick: 120}
	if _, err := decide(s, cmd); err != ErrQueueFull {
		t.Fatalf("without Plus: %v, want ErrQueueFull", err)
	}
	cmd.Plus = true
	evts, err := decide(s, cmd)
	if err != nil {
		t.Fatal(err)
	}
	q := evts[0].(*events.BuildingQueued)
	if q.WaitsFor != first || q.StartTick != 150 || q.FromLevel != 1 || q.ToLevel != 2 {
		t.Errorf("waiting job %+v: want after %s from 150, level 1 → 2", q, first)
	}
	if cost, _, _ := support.BuildingCost(support.Woodcutter, 1); q.Cost != cost {
		t.Errorf("cost %v, want the level 2 cost %v", q.Cost, cost)
	}
	// One waiting job per village.
	s = evolve(s, &cqrs.Envelope{Event: q})
	cmd.QueueID, cmd.Slot, cmd.BuildingType = uuid.New(), 2, support.ResourceFieldLayout(3)[1]
	if _, err := decide(s, cmd); err != ErrQueueFull {
		t.Errorf("a second waiting job: %v, want ErrQueueFull", err)
	}
}

// A Roman's waiting job waits for the job of its own track.
func TestQueueBuilding_WaitingLoop_RomanTrack(t *testing.T) {
	field, building := uuid.New(), uuid.New()
	s := applyEvents(
		villageCreatedEvent(support.Roman),
		&events.BuildingQueued{WorldID: testWorldID, VillageID: testVillageID, QueueID: field, Slot: 1, BuildingType: support.Woodcutter, ToLevel: 1, StartTick: 10, DurationTicks: 500},
		&events.BuildingCompleted{WorldID: testWorldID, VillageID: testVillageID, Slot: 26, BuildingType: support.MainBuilding, NewLevel: 1},
		&events.BuildingQueued{WorldID: testWorldID, VillageID: testVillageID, QueueID: building, Slot: 26, BuildingType: support.MainBuilding, FromLevel: 1, ToLevel: 2, StartTick: 10, DurationTicks: 90},
	)
	s.village.Balance = support.Resources{10000, 10000, 10000, 10000}
	s.village.Exists = true
	evts, err := decide(s, Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: uuid.New(), Slot: 26, BuildingType: support.MainBuilding, CurrentTick: 20, Plus: true})
	if err != nil {
		t.Fatal(err)
	}
	if q := evts[0].(*events.BuildingQueued); q.WaitsFor != building || q.StartTick != 100 || q.ToLevel != 3 {
		t.Errorf("Roman waiting job %+v: want after the Main Building at 100, to level 3", q)
	}
}

// A rescheduled waiting job counts as at work: the next one may wait
// again.
func TestQueueBuilding_RescheduledJobIsAtWork(t *testing.T) {
	first, second := uuid.New(), uuid.New()
	s := applyEvents(
		villageCreatedEvent(support.Gual),
		&events.BuildingQueued{WorldID: testWorldID, VillageID: testVillageID, QueueID: first, Slot: 1, BuildingType: support.Woodcutter, ToLevel: 1, StartTick: 0, DurationTicks: 50},
		&events.BuildingQueued{WorldID: testWorldID, VillageID: testVillageID, QueueID: second, Slot: 2, BuildingType: support.ResourceFieldLayout(3)[1], ToLevel: 1, StartTick: 50, DurationTicks: 50, WaitsFor: first},
		&events.BuildingCancelled{WorldID: testWorldID, VillageID: testVillageID, QueueID: first, Slot: 1},
		&events.BuildingRescheduled{WorldID: testWorldID, VillageID: testVillageID, QueueID: second, Slot: 2, ToLevel: 1, StartTick: 20, DurationTicks: 50},
	)
	s.village.Balance = support.Resources{10000, 10000, 10000, 10000}
	s.village.Exists = true
	evts, err := decide(s, Command{WorldID: testWorldID, VillageID: testVillageID, PlayerID: testPlayerID, QueueID: uuid.New(), Slot: 3, BuildingType: support.ResourceFieldLayout(3)[2], CurrentTick: 30, Plus: true})
	if err != nil {
		t.Fatal(err)
	}
	if q := evts[0].(*events.BuildingQueued); q.WaitsFor != second || q.StartTick != 70 {
		t.Errorf("after the reschedule: %+v, want waiting for the second from 70", q)
	}
}
