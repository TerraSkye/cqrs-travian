// Package golden holds the fixture the screens' golden tests share: the new
// village and player that tools/php-reference creates in the legacy PHP game
// (Roman player "Golden", resource layout 3), so a Go screen can be rendered
// for the same state the PHP page in its testdata was fetched for.
package golden

import (
	"context"

	"cqrs-travian/engine/economy"
	"cqrs-travian/engine/slices/player_villages"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"cqrs-travian/screens/layout"

	"github.com/google/uuid"
)

const (
	WorldID  = "w"
	Username = "Golden"
)

// PlayerID is Golden's.
var PlayerID = uuid.MustParse("00000000-0000-0000-0000-000000000006")

// Village is Golden's new village: every resource field at level 0, the
// Main Building at level 1, 750 of everything in an 800 storage.
func Village() *village_overview.Village {
	v := &village_overview.Village{
		Village: economy.Village{
			Tribe:   support.Roman,
			Speed:   1,
			Balance: support.Resources{750, 750, 750, 750},
		},
		VillageID: uuid.MustParse("00000000-0000-0000-0000-000000000001"),
		PlayerID:  PlayerID,
		Name:      "Golden's village",
		IsCapital: true,
		Loyalty:   100,
		Resources: support.Resources{750, 750, 750, 750},
	}
	for i, tt := range support.ResourceFieldLayout(3) {
		v.Slots[i+1] = village_overview.Slot{Type: tt}
	}
	v.Slots[26] = village_overview.Slot{Type: support.MainBuilding, Level: 1}
	return v
}

// Equipped is Golden's village after `php-reference state troops` and
// `state queue`: a rally point at level 1, 10 Legionnaires at home, and the
// Woodcutter on slot 1 upgrading to level 1.
func Equipped() *village_overview.Village {
	v := Village()
	v.Slots[39] = village_overview.Slot{Type: support.RallyPoint, Level: 1}
	v.Troops = support.Troops{support.Legionnaire: 10}
	v.Queue = []village_overview.QueueItem{{QueueID: uuid.MustParse("00000000-0000-0000-0000-000000000002"), Slot: 1, BuildingType: v.Slots[1].Type, ToLevel: 1, EndTick: v.CurrentTick + 260}}
	return v
}

// Looped is Golden's village with a running Plus account after `state
// plus` and `state queue` (queued: the Woodcutter on slot 1 to level 1);
// waiting adds the second `state queue`, the Woodcutter to level 2 in the
// waiting loop.
func Looped(waiting bool) *village_overview.Village {
	v := Village()
	v.Plus = true
	v.Queue = []village_overview.QueueItem{{QueueID: uuid.MustParse("00000000-0000-0000-0000-000000000002"), Slot: 1, BuildingType: v.Slots[1].Type, ToLevel: 1, EndTick: v.CurrentTick + 260}}
	if waiting {
		v.Queue = append(v.Queue, village_overview.QueueItem{QueueID: uuid.MustParse("00000000-0000-0000-0000-000000000003"), Slot: 1, BuildingType: v.Slots[1].Type, ToLevel: 2, EndTick: v.CurrentTick + 940, Waiting: true})
	}
	return v
}

// PlusContext is Context with the Plus account running (the header's
// Plus button active).
func PlusContext(ctx context.Context) context.Context {
	return layout.WithChrome(ctx, layout.Chrome{Unread: layout.Unread{Messages: true}, Plus: true, PlayerID: PlayerID, Hour: Noon()})
}

// Town is Golden's village after `php-reference state town` and `state
// troops`: the Main Building at 3, a level 1 Warehouse, Granary, Barracks,
// Marketplace, Academy, Embassy and Cranny on slots 19-25, the rally point
// and 10 Legionnaires at home.
func Town() *village_overview.Village {
	v := Village()
	v.Slots[39] = village_overview.Slot{Type: support.RallyPoint, Level: 1}
	v.Troops = support.Troops{support.Legionnaire: 10}
	for slot, t := range map[int]support.BuildingType{19: support.Warehouse, 20: support.Granary, 21: support.Barracks, 22: support.Marketplace, 23: support.Academy, 24: support.Embassy, 25: support.Cranny} {
		v.Slots[slot] = village_overview.Slot{Type: t, Level: 1}
	}
	v.Slots[26] = village_overview.Slot{Type: support.MainBuilding, Level: 3}
	return v
}

// Villages is Golden's village list: the one village.
func Villages(v *village_overview.Village) []player_villages.Village {
	return []player_villages.Village{{VillageID: v.VillageID, Name: v.Name, IsCapital: true}}
}

// Context carries Golden's page chrome: no Plus, no gold, the welcome
// message unread.
func Context(ctx context.Context) context.Context {
	return layout.WithChrome(ctx, layout.Chrome{Unread: layout.Unread{Messages: true}, PlayerID: PlayerID, Hour: Noon()})
}

// Noon pins the header's day/night icon to day, as the PHP pages were
// fetched by day.
func Noon() *int {
	noon := 12
	return &noon
}
