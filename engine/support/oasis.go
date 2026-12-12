package support

import (
	"math/rand"
	"strconv"

	"github.com/google/uuid"
)

type OasisType string

const (
	OasisWood25       OasisType = "wood_25"
	OasisWood25Crop25 OasisType = "wood_25_crop_25"
	OasisClay25       OasisType = "clay_25"
	OasisClay25Crop25 OasisType = "clay_25_crop_25"
	OasisIron25       OasisType = "iron_25"
	OasisIron25Crop25 OasisType = "iron_25_crop_25"
	OasisCrop25       OasisType = "crop_25"
	OasisCrop50       OasisType = "crop_50"
	OasisWood50       OasisType = "wood_50"
	OasisClay50       OasisType = "clay_50"
	OasisIron50       OasisType = "iron_50"
)

// An unoccupied oasis as the legacy odata row held it
// (var/db/datagen-oasis-troops-regen.sql:59-72): it starts with 800 of
// every resource and stores at most 800 (maxstore, maxcrop), produces
// OASIS_*_MULTIPLIER × SPEED per hour of each (install/data
// /constant_format.tpl:128-135, the installer's default multiplier 40:
// install/templates/config.tpl:193-207), and its animals grow back every
// NATURE_REGTIME seconds (the installer's default 12 hours: install
// /templates/config.tpl:182-189; Automation::regenerateOasisTroops).
const (
	OasisName              = "Unoccupied oasis"
	OasisStartStock        = 800
	OasisStorage           = 800
	OasisProductionPerHour = 40
	NatureRegrowthSeconds  = 43200
	// NatureCap is the count an animal type grows back up to: the legacy
	// rolled the cap between 15 and 44 for a plain oasis ("high" 0:
	// datagen-oasis-troops-regen.sql:43-44, 138-143), 30 on average.
	NatureCap = 30
)

// AnimalRange is one animal type of an oasis with the counts the legacy
// rolled for it, Min to Max inclusive (the SQL's FLOOR(a + RAND() × b) is
// a to a+b−1).
type AnimalRange struct {
	Type     TroopType
	Min, Max int
}

// OasisAnimalRanges lists the animals of an oasis layout (world.Tile
// LayoutID, the legacy oasistype) with the counts each spawn and regrowth
// adds (var/db/datagen-oasis-troops-regen.sql:107-549).
func OasisAnimalRanges(layout uint64) []AnimalRange {
	switch layout {
	case 1, 2: // +25% lumber (:107-114)
		return []AnimalRange{{WildBoar, 5, 14}, {Wolf, 0, 4}, {Bear, 0, 4}}
	case 3: // +25% lumber, +25% crop (:161-170)
		return []AnimalRange{{WildBoar, 5, 19}, {Wolf, 0, 4}, {Bear, 0, 4}, {Crocodile, 0, 4}, {Elephant, 0, 2}}
	case 4, 5: // +25% clay (:217-224)
		return []AnimalRange{{Rat, 10, 24}, {Spider, 5, 19}, {WildBoar, 0, 9}}
	case 6: // +25% clay, +25% crop (:268-276)
		return []AnimalRange{{Rat, 15, 34}, {Spider, 10, 24}, {WildBoar, 0, 9}, {Elephant, 0, 2}}
	case 7, 8: // +25% iron (:320-327)
		return []AnimalRange{{Rat, 10, 24}, {Spider, 5, 19}, {Bat, 0, 9}}
	case 9: // +25% iron, +25% crop (:371-379)
		return []AnimalRange{{Rat, 15, 34}, {Spider, 10, 24}, {Bat, 0, 9}, {Tiger, 0, 2}}
	case 10, 11: // +25% crop (:423-432)
		return []AnimalRange{{Rat, 5, 19}, {Snake, 5, 14}, {Bear, 0, 9}, {Crocodile, 0, 4}, {Tiger, 0, 4}}
	case 12: // +50% crop (:483-493)
		return []AnimalRange{{Rat, 10, 24}, {Snake, 5, 14}, {Bear, 0, 9}, {Crocodile, 0, 4}, {Tiger, 0, 4}, {Elephant, 0, 2}}
	}
	return nil
}

// RollOasisAnimals rolls an oasis's animals with roll, which returns a
// count from lo to hi inclusive.
func RollOasisAnimals(layout uint64, roll func(lo, hi int) int) Troops {
	animals := make(Troops)
	for _, r := range OasisAnimalRanges(layout) {
		if n := roll(r.Min, r.Max); n > 0 {
			animals[r.Type] += int64(n)
		}
	}
	return animals
}

// InitialOasisAnimals is what an oasis holds before anyone raided it: the
// legacy rolled them at the installation; here they are rolled from the
// world's seed and the tile's id, so every reader (the map's tile page,
// the first raid) sees the same animals without an event per oasis.
func InitialOasisAnimals(layout uint64, seed int64, tileID int) Troops {
	rng := rand.New(rand.NewSource(seed*1000003 + int64(tileID)))
	return RollOasisAnimals(layout, func(lo, hi int) int { return lo + rng.Intn(hi-lo+1) })
}

// RegrownAnimals is what an oasis holds intervals regrowth periods after
// it held animals: the legacy added a fresh roll of each type to an oasis
// still at or below its cap (datagen-oasis-troops-regen.sql:108-159,
// per type); as a calculation it adds the average of each roll to every
// type at or below NatureCap, per period.
func RegrownAnimals(animals Troops, layout uint64, intervals int64) Troops {
	out := make(Troops, len(animals))
	for tt, n := range animals {
		if n > 0 {
			out[tt] = n
		}
	}
	ranges := OasisAnimalRanges(layout)
	for i := int64(0); i < intervals; i++ {
		grew := false
		for _, r := range ranges {
			if out[r.Type] <= NatureCap {
				out[r.Type] += int64((r.Min + r.Max) / 2)
				grew = true
			}
		}
		if !grew {
			break
		}
	}
	return out
}

// RegrowthIntervals is how many regrowth periods elapsed ticks span.
func RegrowthIntervals(elapsedTicks int64) int64 {
	if elapsedTicks <= 0 {
		return 0
	}
	return elapsedTicks * SecondsPerTick / NatureRegrowthSeconds
}

// OasisStock is an oasis's stock elapsed ticks after it held balance:
// OASIS_*_PRODUCTION (the multiplier × speed) per hour of each resource
// (Automation::updateORes), capped at the storage (modifyOasisResource
// mode 1).
func OasisStock(balance Resources, elapsedTicks int64, speed int) Resources {
	if elapsedTicks < 0 {
		elapsedTicks = 0
	}
	produced := int64(OasisProductionPerHour*max(speed, 1)) * elapsedTicks * SecondsPerTick / SecondsPerHour
	var out Resources
	for i := range balance {
		out[i] = min(max(balance[i], 0)+produced, OasisStorage)
	}
	return out
}

// OasisID is the oasis aggregate's id for a tile of a world, the same on
// every read (UUID v5 of the tile's id in the world's namespace).
func OasisID(worldID uuid.UUID, tileID int) uuid.UUID {
	return uuid.NewSHA1(worldID, []byte("oasis:"+strconv.Itoa(tileID)))
}
