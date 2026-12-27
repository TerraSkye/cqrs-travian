package karte_detail

import (
	"time"

	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// title names the tile as Templates/Map/vilview.tpl did.
func title(d pageData) string {
	switch {
	case d.Tile == nil:
		return "Map"
	case !d.Tile.IsVillage:
		return "Unoccupied oasis"
	case d.Tile.Occupied:
		return d.Tile.Village
	}
	return "Abandoned valley"
}

// tileClass is the detailed map sprite: f<layout> for a valley or village,
// w<type> for an oasis.
func tileClass(t *world_map.TileReadModel) string {
	if t.IsVillage {
		return "f" + strconv.FormatUint(t.Tile.LayoutID(), 10)
	}
	return "w" + strconv.FormatUint(t.Tile.LayoutID(), 10)
}

func tileAlt(t *world_map.TileReadModel) string {
	if t.IsVillage {
		return t.Tile.LayoutStr()
	}
	var parts []string
	for _, b := range oasisBonuses(t) {
		parts = append(parts, b.Text)
	}
	return strings.Join(parts, " and ")
}

// layoutCounts splits "4-4-4-6" into the field counts.
func layoutCounts(t *world_map.TileReadModel) [4]string {
	parts := strings.Split(t.Tile.LayoutStr(), "-")
	var out [4]string
	for i := range out {
		if i < len(parts) {
			out[i] = parts[i]
		}
	}
	return out
}

type bonus struct {
	Icon     string
	Resource string
	Text     string
}

// oasisBonuses lists an oasis type's production bonuses (vilview.tpl):
// 1-2 lumber, 3 lumber and crop, 4-5 clay, 6 clay and crop, 7-8 iron,
// 9 iron and crop, 10-11 crop, 12 crop 50%.
func oasisBonuses(t *world_map.TileReadModel) []bonus {
	lumber := bonus{"r1", "Lumber", "25% Lumber"}
	clay := bonus{"r2", "Clay", "25% Clay"}
	iron := bonus{"r3", "Iron", "25% Iron"}
	crop := bonus{"r4", "Crop", "25% Crop"}
	switch t.Tile.LayoutID() {
	case 1, 2:
		return []bonus{lumber}
	case 3:
		return []bonus{lumber, crop}
	case 4, 5:
		return []bonus{clay}
	case 6:
		return []bonus{clay, crop}
	case 7, 8:
		return []bonus{iron}
	case 9:
		return []bonus{iron, crop}
	case 10, 11:
		return []bonus{crop}
	case 12:
		return []bonus{{"r4", "Crop", "50% Crop"}}
	}
	return nil
}

func tribeName(t support.Tribe) string {
	switch t {
	case support.Roman:
		return "Romans"
	case support.Teutons:
		return "Teutons"
	case support.Gual:
		return "Gauls"
	}
	return "-"
}

func slotOf(v *village_overview.Village, types ...support.BuildingType) int {
	for _, t := range types {
		for s := 1; s <= village_overview.MaxSlot; s++ {
			if v.Slots[s].Type == t && v.Slots[s].Level >= 1 {
				return s
			}
		}
	}
	return 0
}

func residenceSlot(v *village_overview.Village) int {
	return slotOf(v, support.Residence, support.Palace)
}
func rallyPointSlot(v *village_overview.Village) int  { return slotOf(v, support.RallyPoint) }
func marketplaceSlot(v *village_overview.Village) int { return slotOf(v, support.Marketplace) }

// foundReason is the reason founding is not possible, in the short form
// vilview.tpl used after "Found new village".
func foundReason(d pageData) string {
	v := d.Village
	settlers := v.SettlersAtHome()
	needed := support.CulturePointsNeeded(d.Culture.Villages+1, v.Speed)
	switch {
	case settlers >= support.SettlersPerVillage && d.Culture.Total < needed:
		return strconv.FormatInt(d.Culture.Total, 10) + "/" + strconv.FormatInt(needed, 10) + " culture points"
	case rallyPointSlot(v) == 0:
		return "build a rally point"
	case settlers < support.SettlersPerVillage:
		return strconv.Itoa(settlers) + "/3 settlers available"
	}
	if reason, ok := v.CanFound(d.Culture.Total, d.Culture.Villages); !ok {
		return reason
	}
	return ""
}

// reportsOn picks the player's last five reports on the village:
// the attacks on it and the scouting of it, or for a village of the
// player's own the attacks it defended (vilview.tpl's $limit).
func reportsOn(all []battle_reports.Report, village uuid.UUID, own bool) []battle_reports.Report {
	var out []battle_reports.Report
	for _, r := range all {
		if r.Defender.VillageID != village {
			continue
		}
		kind := r.NoticeType()
		if own && (kind < 4 || kind > 7) || !own && kind >= 8 && (kind < 18 || kind > 22) {
			continue
		}
		if out = append(out, r); len(out) == 5 {
			break
		}
	}
	return out
}

// reportedAt is when a report of tick happened, as vilview.tpl dated
// them: "today 05:50", counted back from the village's tick now.
func reportedAt(tick int64, v *village_overview.Village) string {
	var current int64
	if v != nil {
		current = v.CurrentTick
	}
	now := time.Now()
	at := support.TickTime(tick, current, now)
	day, _ := support.MessageTime(at, now)
	return day + " " + at.In(now.Location()).Format("15:04")
}

// simulatorLink is the oasis's "Combat Simulator" link (vilview.tpl:
// 133-136, 478-484): Nature with the animals as u31..u40, empty when
// no animal holds the oasis.
func simulatorLink(worldPath string, animals support.Troops) string {
	link := ""
	for t := support.Rat; t <= support.Elephant; t++ {
		if n := animals[t]; n > 0 {
			if link == "" {
				link = worldPath + "/warsim?target=4"
			}
			link += "&u" + strconv.Itoa(int(t)) + "=" + strconv.FormatInt(n, 10)
		}
	}
	return link
}
