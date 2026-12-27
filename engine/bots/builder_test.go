package bots

import (
	"testing"

	"cqrs-travian/engine/economy"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"

	"github.com/google/uuid"
)

// fresh is a new village: the 4-4-4-6 fields at level 0, the Main
// Building at 1, the starting resources.
func fresh() *village_overview.Village {
	v := &village_overview.Village{IsCapital: true, Village: economy.Village{Exists: true, Tribe: support.Roman, Speed: 1, Balance: economy.StartingResources}}
	for i, t := range support.ResourceFieldLayout(3) {
		v.Slots[i+1] = economy.Slot{Type: t}
	}
	v.Slots[support.MainBuildingSlot] = economy.Slot{Type: support.MainBuilding, Level: 1}
	return v
}

func TestTheBuilderStartsWithTheScarcestField(t *testing.T) {
	v := fresh()
	job, ok := Builder(v)
	if !ok || job.Slot < 1 || job.Slot > support.ResourceFieldSlots || v.Slots[job.Slot].Level != 0 {
		t.Fatalf("first job %+v %v", job, ok)
	}
	// All fields equal: the resource with the fewest fields comes first,
	// never crop (six of them).
	if job.Type == support.Cropland {
		t.Errorf("started with a Cropland")
	}
}

func TestTheBuilderWaitsForTheQueueAndForResources(t *testing.T) {
	v := fresh()
	v.Queue = []village_overview.QueueItem{{QueueID: uuid.New(), Slot: 1}}
	if _, ok := Builder(v); ok {
		t.Errorf("queued while busy")
	}
	v = fresh()
	v.Balance = support.Resources{}
	if _, ok := Builder(v); ok {
		t.Errorf("queued without resources")
	}
}

func TestTheBuilderEnlargesAFullStore(t *testing.T) {
	v := fresh()
	v.Balance = support.Resources{790, 300, 300, 300}
	job, ok := Builder(v)
	if !ok || job.Type != support.Warehouse || job.Slot <= support.ResourceFieldSlots || job.Slot == support.MainBuildingSlot {
		t.Fatalf("job %+v %v, want a new Warehouse", job, ok)
	}
	v.Slots[job.Slot] = economy.Slot{Type: support.Warehouse, Level: 1}
	v.Balance = support.Resources{300, 300, 300, 790}
	if job, ok := Builder(v); !ok || job.Type != support.Granary {
		t.Errorf("job %+v %v, want a Granary", job, ok)
	}
}

func TestTheBuilderRaisesTheMainBuildingWithTheFields(t *testing.T) {
	v := fresh()
	for slot := 1; slot <= support.ResourceFieldSlots; slot++ {
		v.Slots[slot].Level = 2
	}
	v.Balance = support.Resources{500, 500, 500, 500}
	if job, ok := Builder(v); !ok || job.Type != support.MainBuilding {
		t.Errorf("job %+v %v, want the Main Building", job, ok)
	}
	v.Slots[support.MainBuildingSlot].Level = 2
	if job, ok := Builder(v); !ok || job.Slot > support.ResourceFieldSlots {
		t.Errorf("job %+v %v, want a field", job, ok)
	}
}

func TestTheBuilderFeedsItsPeopleFirst(t *testing.T) {
	v := fresh()
	// Fields up, crop at 0: the people eat all the crop.
	for slot := 1; slot <= support.ResourceFieldSlots; slot++ {
		if v.Slots[slot].Type != support.Cropland {
			v.Slots[slot].Level = 5
		}
	}
	v.Slots[support.MainBuildingSlot].Level = 10
	if v.FeedsMore(2) {
		t.Skip("the fixture still feeds more")
	}
	if job, ok := Builder(v); !ok || job.Type != support.Cropland {
		t.Errorf("job %+v %v, want a Cropland", job, ok)
	}
}

func TestTheBuilderRestsWhenDone(t *testing.T) {
	v := fresh()
	for slot := 1; slot <= support.ResourceFieldSlots; slot++ {
		v.Slots[slot].Level = fieldCap
	}
	v.Slots[support.MainBuildingSlot].Level = mainBuildingCap
	v.Balance = support.Resources{100, 100, 100, 100}
	if job, ok := builderWish(v); ok {
		t.Errorf("still building %+v", job)
	}
}
