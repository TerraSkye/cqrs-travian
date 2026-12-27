package ui

import (
	"bytes"
	"cqrs-travian/engine/economy"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/google/uuid"
)

func TestTrainingRendersOptionsAndBatches(t *testing.T) {
	v := &village_overview.Village{
		Village:    economy.Village{Tribe: support.Roman, Speed: 1, Balance: support.Resources{750, 750, 750, 750}, Troops: support.Troops{support.Legionnaire: 3}},
		Resources:  support.Resources{750, 750, 750, 750},
		Researched: map[support.TroopType]bool{},
		Training:   []village_overview.TrainingBatch{{QueueID: uuid.New(), TroopType: support.Legionnaire, Amount: 2, BuildingSlot: 20, TicksPerUnit: 1600, EndTick: 3200}},
	}
	v.Slots[20] = village_overview.Slot{Type: support.Barracks, Level: 1}

	var out bytes.Buffer
	if err := BuildingDetails("/w", v, 20, "", NewTimers(), Culture{}, Extras{}).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		`<h1>Barracks <span class="level">Level 1</span></h1>`,
		`class="unit u1"`, `Legionnaire</a> <span class="info">(Available: 3)</span>`,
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
	v := &village_overview.Village{Village: economy.Village{Tribe: support.Roman, Speed: 1, Balance: support.Resources{100, 100, 100, 100}}, Resources: support.Resources{100, 100, 100, 100}}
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
	v := &village_overview.Village{Village: economy.Village{Tribe: support.Roman, Speed: 1, Balance: support.Resources{100000, 100000, 100000, 100000}}, Resources: support.Resources{100000, 100000, 100000, 100000}, Researched: map[support.TroopType]bool{}}
	v.Slots[24] = village_overview.Slot{Type: support.TownHall, Level: 10}
	var out bytes.Buffer
	if err := BuildingDetails("/w", v, 24, "", NewTimers(), Culture{}, Extras{}).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{"Small celebration (500 culture points)", "Great celebration (2000 culture points)", `action="/w/build/celebrate"`, "17:15:17", "43:08:11"} {
		if !strings.Contains(html, want) {
			t.Errorf("Town Hall page lacks %q", want)
		}
	}
}

func TestRallyPointRendersTheLegacyTables(t *testing.T) {
	v := rallyFixture()
	var out bytes.Buffer
	if err := BuildingDetails("/w", v, 39, "", NewTimers(), Culture{}, Extras{}).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		`<div id="textmenu">`, `href="/w/build?id=39" class="selected">Overview</a>`, `href="/w/a2b">Send troops</a>`, `href="/w/warsim">Combat Simulator</a>`,
		// Incoming: the attack (units of the attacker's tribe, counts hidden) and the returning party with its bounty; the scouts are not shown.
		`<h4>Incoming troops (2)</h4>`, `href="/w/karte?d=14&amp;c=a0">Gaul town</a>`, `Attack on Rome</a>`, `class="unit u22"`, `<td class="none">?</td>`,
		`Return from Carthage</a>`, `<tbody class="goods">`, `<th>Bounty</th>`, `>10 | <img class="r2"`, `>100/100</div>`,
		// The village's own troops and the stationed Gauls, each with upkeep; each with its Send back link (a2b?w= for guests, ?r= for own troops abroad).
		`<h4>Troops in the village</h4>`, `href="/w/karte?d=11&amp;c=a0">Rome</a>`, `Own troops</a>`, `class="unit u1"`, `<td>12</td>`, `<th>Upkeep</th><td colspan="10">12<img class="r4"`,
		`Troops from Gaul town</a>`, `class="unit u21"`, `<td>7</td>`, `<div class="sup">7<img class="r4"`, `<div class="sback"><a href="/w/a2b?w=`,
		`<h4>Troops in other villages</h4>`, `Reinforcement for Carthage</a>`, `<td>4</td>`, `<div class="sback"><a href="/w/a2b?r=`,
		// On their way: the raid and the attack with its catapult target; timers numbered without gaps.
		`<h4>Troops on their way</h4>`, `Raid on Unoccupied oasis</a>`, `<td>3</td>`, `Attack on Carthage</a>`, `<th>Catapult target</th>`, `>Warehouse</td>`, `>-</td>`,
		`<span id="timer1">0:05:00</span> h</div>`, `<span id="timer2">0:20:00</span>`, `<span id="timer3">0:10:00</span>`, `<span id="timer4">0:15:00</span>`, `<div class="at small">at `,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Rally Point page lacks %q", want)
		}
	}
	if strings.Contains(html, "Scouting Rome") || strings.Contains(html, `name="t1"`) || strings.Contains(html, "timer5") {
		t.Errorf("Rally Point page shows the scouts, a send form or a fifth timer")
	}
	// Only the raid sent just now can still be called back: not the attack
	// sent 100 seconds ago, nor the parties coming home or coming in.
	abort := `<div class="abort"><a href="/w/build?id=39&amp;mode=troops&amp;cancel=1&amp;moveid=` + v.TroopsOut[0].MovementID.String() + `">`
	if !strings.Contains(html, abort) || strings.Count(html, `class="abort"`) != 1 {
		t.Errorf("abort links: %d, want the raid's", strings.Count(html, `class="abort"`))
	}
}

// rallyFixture is a village with every kind of party the Rally Point
// shows: an attack and scouts coming in, a raid returning with loot, a
// raid and an attack on their way, a stationed reinforcement and own
// troops abroad.
func rallyFixture() *village_overview.Village {
	v := &village_overview.Village{Name: "Rome", TileID: 11, Village: economy.Village{Tribe: support.Roman, Speed: 1, Troops: support.Troops{support.Legionnaire: 12}, Guests: support.Troops{support.Phalanx: 7}}, Researched: map[support.TroopType]bool{},
		TroopsOut: []village_overview.TroopMovement{
			{MovementID: uuid.New(), Troops: support.Troops{support.Legionnaire: 3}, MovementType: support.MovementRaid, ArrivalTick: 600, ToName: "Unoccupied oasis", TargetIsOasis: true, ToTileID: 12},
			{MovementID: uuid.New(), Troops: support.Troops{support.Legionnaire: 2}, MovementType: support.MovementRaid, ArrivalTick: 300, Returning: true, Resources: support.Resources{10, 20, 30, 40}, ToName: "Carthage", ToTileID: 13},
			{MovementID: uuid.New(), Troops: support.Troops{support.Legionnaire: 1, support.FireCatapult: 2}, MovementType: support.MovementAttack, ArrivalTick: 900, DepartureTick: -100, ToName: "Carthage", ToTileID: 13, CatapultTarget: support.Warehouse},
		},
		TroopsIncoming: []village_overview.TroopMovement{
			{MovementID: uuid.New(), FromVillageID: uuid.New(), FromName: "Gaul town", FromTribe: support.Gual, FromTileID: 14, ToName: "Rome", ToTileID: 11, Troops: support.Troops{support.Swordsman: 9}, MovementType: support.MovementAttack, ArrivalTick: 1200},
			{MovementID: uuid.New(), FromName: "Scouts", FromTribe: support.Teutons, Troops: support.Troops{support.Scout: 1}, MovementType: support.MovementSpy, ArrivalTick: 100},
		},
		Reinforcements: []village_overview.Reinforcement{{MovementID: uuid.New(), FromVillageID: uuid.New(), FromName: "Gaul town", FromTribe: support.Gual, FromTileID: 14, Troops: support.Troops{support.Phalanx: 7}}},
		Abroad:         []village_overview.StationedParty{{MovementID: uuid.New(), ToName: "Carthage", ToTileID: 13, Troops: support.Troops{support.Praetorian: 4}}},
	}
	v.Slots[39] = village_overview.Slot{Type: support.RallyPoint, Level: 1}
	return v
}

// The waiting loop on the build page and in the queue (upgrade.tpl code
// 9, Building.tpl): a Gaul with a field at work may queue one more job
// with Plus, the level after on the same field, marked "(waiting loop)";
// without Plus the workers are busy; with a job waiting nothing more.
func TestWaitingLoop(t *testing.T) {
	v := &village_overview.Village{Village: economy.Village{Tribe: support.Gual, Speed: 1, Balance: support.Resources{5000, 5000, 5000, 5000}}, Resources: support.Resources{5000, 5000, 5000, 5000}}
	for i, tt := range support.ResourceFieldLayout(3) {
		v.Slots[i+1] = village_overview.Slot{Type: tt}
	}
	v.Slots[1].Level = 1
	v.Queue = []village_overview.QueueItem{{QueueID: uuid.New(), Slot: 1, BuildingType: v.Slots[1].Type, ToLevel: 2, EndTick: 100}}
	render := func(c templ.Component) string {
		var out bytes.Buffer
		if err := c.Render(t.Context(), &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	details := func() string { return render(BuildingDetails("/w", v, 1, "", NewTimers(), Culture{}, Extras{})) }

	if html := details(); !strings.Contains(html, "The workers are already at work. (waiting loop)") || strings.Contains(html, "Upgrade to level") {
		t.Error("without Plus the field's workers should be busy")
	}
	v.Plus = true
	html := details()
	for _, want := range []string{"for upgrading to level 3", "Upgrade to level 3.</a>", `<span class="none">(waiting loop)</span>`} {
		if !strings.Contains(html, want) {
			t.Errorf("with Plus the page lacks %q", want)
		}
	}
	v.Queue = append(v.Queue, village_overview.QueueItem{QueueID: uuid.New(), Slot: 1, BuildingType: v.Slots[1].Type, ToLevel: 3, EndTick: 200, Waiting: true})
	if html := details(); !strings.Contains(html, "The workers are already at work.") || strings.Contains(html, "Upgrade to level 4.</a>") {
		t.Error("a second waiting job is offered")
	}
	if q := render(BuildQueue("/w", v, NewTimers())); !strings.Contains(q, "(Level 3)") || !strings.Contains(q, "(waiting loop)") {
		t.Errorf("the queue does not mark the waiting job: %s", q)
	}
}
