package ui

import (
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
)

// splitSoon divides the buildings still missing requirements over the two
// lists of Templates/Build/avaliable.tpl: "soon available" for the ones a
// few steps away, and "more" for the rest.
func splitSoon(v *village_overview.Village, opts []village_overview.BuildOption) (soon, more []village_overview.BuildOption) {
	for _, o := range opts {
		if soonAvailable(v, o.Type) {
			soon = append(soon, o)
		} else {
			more = append(more, o)
		}
	}
	return soon, more
}

// soonAvailable ports the conditions avaliable.tpl put a building in the
// "soon available" list on, by the levels of what the village has.
func soonAvailable(v *village_overview.Village, t support.BuildingType) bool {
	lvl := v.TypeLevel
	mb := lvl(support.MainBuilding)
	between := func(n, lo, hi int) bool { return n >= lo && n <= hi }
	switch t {
	case support.Trapper:
		return lvl(support.RallyPoint) == 0
	case support.HerosMansion, support.Barracks:
		return mb <= 2 || lvl(support.RallyPoint) == 0
	case support.Armoury:
		return mb <= 2 || lvl(support.Academy) == 0
	case support.GrainMill:
		return lvl(support.Cropland) <= 4
	case support.Marketplace:
		return mb <= 2 || lvl(support.Granary) == 0 || lvl(support.Warehouse) == 0
	case support.Residence:
		return mb <= 4
	case support.Academy:
		return mb <= 2 || lvl(support.Barracks) <= 2
	case support.Palace:
		return lvl(support.Embassy) == 0 || between(mb, 2, 4)
	case support.Blacksmith:
		return lvl(support.Academy) <= 2 || mb <= 2
	case support.StonemasonsLodge:
		return between(lvl(support.Palace), 1, 2) && between(mb, 2, 4)
	case support.Stable:
		return between(lvl(support.Blacksmith), 1, 2) || between(lvl(support.Academy), 2, 4)
	case support.Treasury:
		return between(mb, 5, 9)
	case support.Brickyard:
		return between(lvl(support.ClayPit), 5, 9) && between(mb, 2, 4)
	case support.Sawmill:
		return between(lvl(support.Woodcutter), 5, 9) && between(mb, 2, 4)
	case support.IronFoundry:
		return between(lvl(support.IronMine), 5, 9) && between(mb, 2, 4)
	case support.Workshop:
		return between(lvl(support.Academy), 5, 9) && between(mb, 2, 4)
	case support.TournamentSquare:
		return between(lvl(support.RallyPoint), 7, 14)
	case support.Bakery:
		mill, crop := lvl(support.GrainMill) >= 1, lvl(support.Cropland) >= 5
		return mill && crop || mb >= 2 && (mill || crop)
	case support.TownHall:
		return between(mb, 5, 9) || between(lvl(support.Academy), 5, 9)
	case support.TradeOffice:
		return between(lvl(support.Marketplace), 10, 19) || between(lvl(support.Stable), 5, 9)
	case support.HorseDrinkingTrough:
		return between(lvl(support.RallyPoint), 5, 9) || between(lvl(support.Stable), 10, 19)
	case support.Brewery:
		return between(lvl(support.RallyPoint), 5, 9) || between(lvl(support.Granary), 10, 19)
	case support.GreatBarracks:
		return lvl(support.Barracks) >= 18
	case support.GreatStable:
		return lvl(support.Stable) >= 18
	case support.GreatWorkshop:
		return lvl(support.Workshop) >= 18
	}
	return false
}

// prerequisite is one line item of a building's prerequisites on the soon
// lists: a building at a level, with how many levels are still to go
// (Short), or a condition shown struck through as a "not": a building that
// may not stand in the village (a link, like the levels), or the capital.
type prerequisite struct {
	Name   string
	Level  int // 0 for a condition
	Short  int // levels still to go
	Strike bool
	Link   bool
}

// prerequisites lists t's requirements as the original's soon/*.tpl do.
// What another line already implies is left out: a building that needs the
// Palace says nothing of the Residence it excludes, nor of the capital,
// and "only in the capital" is never spelled out (the Brewery's template
// lists only its levels).
func prerequisites(v *village_overview.Village, t support.BuildingType) []prerequisite {
	req := support.RequirementOf(t)
	var out []prerequisite
	implied := map[support.BuildingType]bool{}
	for _, n := range req.Needs {
		out = append(out, prerequisite{Name: n.Type.Name(), Level: n.Level, Short: max(0, n.Level-v.TypeLevel(n.Type)), Link: true})
		if x := support.RequirementOf(n.Type).Excludes; x != 0 {
			implied[x] = true
		}
	}
	if req.Excludes != 0 && !implied[req.Excludes] {
		out = append(out, prerequisite{Name: req.Excludes.Name(), Strike: true, Link: true})
	}
	if req.NonCapitalOnly {
		out = append(out, prerequisite{Name: "Capital", Strike: true})
	}
	return out
}
