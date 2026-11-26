package ui

import (
	"bytes"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestTrainingRendersOptionsAndBatches(t *testing.T) {
	v := &village_overview.Village{
		Tribe:      support.Roman,
		Speed:      1,
		Resources:  support.Resources{750, 750, 750, 750},
		Troops:     map[support.TroopType]int{support.Legionnaire: 3},
		Researched: map[support.TroopType]bool{},
		Training:   []village_overview.TrainingBatch{{QueueID: uuid.New(), TroopType: support.Legionnaire, Amount: 2, BuildingSlot: 20, TicksPerUnit: 1600, EndTick: 3200}},
	}
	v.Slots[20] = village_overview.Slot{Type: support.Barracks, Level: 1}

	var out bytes.Buffer
	if err := BuildingDetails("/w", v, 20, "", NewTimers(), Culture{}).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		`<h1>Barracks <span class="level">Level 1</span></h1>`,
		`class="unit u1"`, `Legionnaire</a> <span class="info">(available: 3)</span>`,
		`name="t1"`, `(5)</a>`, `0:26:40`,
		`class="under_progress"`, `2 Legionnaire`, `<span id="timer1">0:53:20</span>`,
		`action="/w/build/train"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered page lacks %q", want)
		}
	}
	if strings.Contains(html, "Praetorian") {
		t.Error("an unresearched unit is offered")
	}
}

func TestResourceReason(t *testing.T) {
	v := &village_overview.Village{Tribe: support.Roman, Speed: 1, Resources: support.Resources{100, 100, 100, 100}}
	for i, tt := range support.ResourceFieldLayout(3) {
		v.Slots[i+1] = village_overview.Slot{Type: tt} // 8/8/8/12 per hour, no population
	}
	// 160 wood short at 8 per hour: 20 hours.
	if got := resourceReason(v, support.Resources{260, 50, 50, 50}); !strings.HasPrefix(got, "Enough resources in 20:00:00 at ") {
		t.Errorf("resourceReason = %q", got)
	}
	if got := resourceReason(v, support.Resources{900, 0, 0, 0}); got != "Upgrade the Warehouse first." {
		t.Errorf("over capacity: %q", got)
	}
	if got := resourceReason(v, support.Resources{0, 0, 0, 801}); got != "Upgrade the Granary first." {
		t.Errorf("over granary: %q", got)
	}
	v.Slots[26] = village_overview.Slot{Type: support.MainBuilding, Level: 10} // eats 20 crop: production negative
	if got := resourceReason(v, support.Resources{0, 0, 0, 200}); !strings.HasPrefix(got, "Your crop production is negative") {
		t.Errorf("negative crop: %q", got)
	}
}

func TestTownHallOffersCelebrations(t *testing.T) {
	v := &village_overview.Village{Tribe: support.Roman, Speed: 1, Resources: support.Resources{100000, 100000, 100000, 100000}, Troops: map[support.TroopType]int{}, Researched: map[support.TroopType]bool{}}
	v.Slots[24] = village_overview.Slot{Type: support.TownHall, Level: 10}
	var out bytes.Buffer
	if err := BuildingDetails("/w", v, 24, "", NewTimers(), Culture{}).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{"Small celebration (500 culture points)", "Great celebration (2000 culture points)", `action="/w/build/celebrate"`, "17:15:17", "43:08:11"} {
		if !strings.Contains(html, want) {
			t.Errorf("Town Hall page lacks %q", want)
		}
	}
}

func TestRallyPointRendersTroopsAndForm(t *testing.T) {
	v := &village_overview.Village{Name: "Rome", Tribe: support.Roman, Speed: 1, Troops: map[support.TroopType]int{support.Legionnaire: 12}, Researched: map[support.TroopType]bool{},
		TroopsOut:      []village_overview.TroopMovement{{MovementID: uuid.New(), Troops: support.Troops{support.Legionnaire: 3}, MovementType: support.MovementRaid, ArrivalTick: 600}},
		Reinforcements: []village_overview.Reinforcement{{MovementID: uuid.New(), FromVillageID: uuid.New(), Troops: support.Troops{support.Phalanx: 7}}},
	}
	v.Slots[39] = village_overview.Slot{Type: support.RallyPoint, Level: 1}
	var out bytes.Buffer
	if err := BuildingDetails("/w", v, 39, "", NewTimers(), Culture{}).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{"<h2>Troops</h2>", `class="unit u1"`, ">12</td>", "Reinforcement from", "7</td>", "Raid on the way", "3 Legionnaire", `action="/w/build/send-troops"`, `name="t1"`, `value="raid"`, "Upkeep</th><td colspan=\"10\">19"} {
		if !strings.Contains(html, want) {
			t.Errorf("Rally Point page lacks %q", want)
		}
	}
}
