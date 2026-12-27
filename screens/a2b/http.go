// Package a2b is the send-troops page (a2b.php): the troop grid and the
// target form, the confirmation with the mission's options and the
// arrival, and the dispatch of send_troops.Command.
package a2b

import (
	"context"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/send_back_reinforcement"
	"cqrs-travian/engine/slices/send_troops"
	"cqrs-travian/engine/slices/village_overview"
	villageui "cqrs-travian/engine/slices/village_overview/ui"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/world"
	"errors"
	"net/http"
	"strconv"
	"strings"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

// confirmKey is the legacy form's marker of the confirmed step
// (attack.tpl:313, Units::procUnits checks a == 533374).
const confirmKey = "533374"

// Legacy mission codes (the c radio): 1 scouting, 2 reinforcement, 3
// normal attack, 4 raid.
const (
	missionScout     = 1
	missionReinforce = 2
	missionAttack    = 3
	missionRaid      = 4
)

// MakeHttpHandler serves GET /a2b (the form; z=<tile> prefills the
// coordinates, o preselects the raid for an unoccupied oasis, w/r show
// the send-back form of a stationed party) and POST /a2b: the form's
// submit shows the confirmation, the confirmation's submit sends the
// troops, and the send-back form (c=8) sends a party home.
func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus, commandBus *cqrs.CommandBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
	getWorld := cqrs.NewQueryGateway[world_map.Query, *world_map.ReadModel](queryBus)
	getTile := cqrs.NewQueryGateway[world_map.TileQuery, *world_map.TileReadModel](queryBus)
	getByName := cqrs.NewQueryGateway[world_map.VillageByNameQuery, *world_map.VillageByNameReadModel](queryBus)

	load := func(ctx context.Context, worldID string) (pageData, error) {
		session, err := getSession(ctx, active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(ctx)})
		if err != nil {
			return pageData{}, err
		}
		d := pageData{WorldID: worldID, Username: session.Username, Mission: missionReinforce}
		village, err := getVillage(ctx, village_overview.Query{VillageID: session.ActiveVillageID})
		switch {
		case err == nil:
			d.Village = village.Data
		case !errors.Is(err, village_overview.ErrVillageNotFound):
			return d, err
		}
		return d, nil
	}

	render := func(w http.ResponseWriter, r *http.Request, d pageData) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page(d).Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}

	// start loads the page and sends a village without a Rally Point to
	// dorf2, as a2b.php:21-24 did; ok is false when the response is done.
	start := func(w http.ResponseWriter, r *http.Request) (pageData, bool) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return d, false
		}
		if d.Village == nil {
			render(w, r, d)
			return d, false
		}
		if d.Village.RallyPointLevel() < 1 {
			http.Redirect(w, r, "/"+d.WorldID+"/dorf2", http.StatusFound)
			return d, false
		}
		return d, true
	}

	// target finds what stands at the form's coordinates or village
	// name, as Units::checkErrors did, or the message to show.
	target := func(ctx context.Context, d *pageData, r *http.Request) (*world_map.TileReadModel, string) {
		x, y, name := strings.TrimSpace(r.FormValue("x")), strings.TrimSpace(r.FormValue("y")), strings.TrimSpace(r.FormValue("dname"))
		d.X, d.Y, d.DName = x, y, name
		switch {
		case name != "" && (x != "" || y != ""):
			return nil, "Insert name or coordinates"
		case name != "":
			found, err := getByName(ctx, world_map.VillageByNameQuery{WorldID: d.Village.WorldID, Name: name})
			if err != nil || !found.Found {
				return nil, "Village doesn't exist"
			}
			x, y = strconv.Itoa(found.X), strconv.Itoa(found.Y)
			d.X, d.Y = x, y
		}
		xi, errX := strconv.Atoi(x)
		yi, errY := strconv.Atoi(y)
		if errX != nil || errY != nil {
			return nil, "Coordinates do not exist"
		}
		tile, err := getTile(ctx, world_map.TileQuery{WorldID: d.Village.WorldID, X: xi, Y: yi})
		if err != nil || (!tile.Occupied && !tile.IsOasis) {
			return nil, "Coordinates do not exist"
		}
		return tile, ""
	}

	// sendBack is the send-back form's submit (Units::sendTroopsBack):
	// the party by ckey, the counts t1..t10 in its tribe's order.
	sendBack := func(w http.ResponseWriter, r *http.Request, d pageData) {
		key, _ := uuid.Parse(r.FormValue("ckey"))
		sb, err := sendBackOf(r.Context(), d.Village, key, getVillage, getTile)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if sb == nil {
			d.Mission, d.Error = missionReinforce, send_back_reinforcement.ErrNotYours.Error()
			render(w, r, d)
			return
		}
		counts, troops := parseTroops(r, sb.Tribe)
		res, err := commandBus.Dispatch(r.Context(), sb.command(d.Village, troops))
		if err != nil {
			sb.Counts = counts
			d.SendBack, d.Error = sb, rootCause(err).Error()
			render(w, r, d)
			return
		}
		if err := infra.WaitForProjectionAt(r.Context(), village_overview.ProjectionName, res.GlobalPosition); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/"+d.WorldID+"/build?id="+strconv.Itoa(rallyPointSlot(d.Village)), http.StatusFound)
	}

	r.Methods("GET").Path("/a2b").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, ok := start(w, r)
		if !ok {
			return
		}
		q := r.URL.Query()
		// Send back a stationed party (a2b.php:140-160): the host's
		// guests by w, the village's own troops elsewhere by r; another
		// key falls through to the ordinary form, as there.
		for _, k := range []string{"w", "r"} {
			if !q.Has(k) {
				continue
			}
			key, err := uuid.Parse(q.Get(k))
			if err != nil {
				break
			}
			sb, err := sendBackOf(r.Context(), d.Village, key, getVillage, getTile)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			d.SendBack = sb
		}
		if z, err := strconv.Atoi(q.Get("z")); err == nil {
			if wm, err := getWorld(r.Context(), world_map.Query{WorldId: d.Village.WorldID}); err == nil {
				if coord, err := wm.Data.GetCoordinateById(z); err == nil {
					d.X, d.Y = strconv.Itoa(coord.X()), strconv.Itoa(coord.Y())
				}
			}
		}
		if q.Has("o") {
			// An unoccupied oasis: the raid is preselected and the
			// other missions disabled (a2b.php:53-65).
			d.Mission, d.OasisOnly = missionRaid, true
		}
		render(w, r, d)
	})

	r.Methods("POST").Path("/a2b").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, ok := start(w, r)
		if !ok {
			return
		}
		d.Mission, _ = strconv.Atoi(r.FormValue("c"))
		if d.Mission == missionSendBack {
			sendBack(w, r, d)
			return
		}
		counts, troops := parseTroops(r, d.Village.Tribe)
		tile, msg := target(r.Context(), &d, r)
		if tile != nil && tile.IsOasis {
			d.OasisOnly = true
		}
		fail := func(msg string) {
			d.Error = msg
			if d.OasisOnly {
				d.Mission = missionRaid
			} else if d.Mission < missionReinforce || d.Mission > missionRaid {
				d.Mission = missionReinforce
			}
			render(w, r, d)
		}
		if msg != "" {
			fail(msg)
			return
		}
		if r.FormValue("a") != confirmKey {
			// The form's submit: check it as Units::checkErrors did and
			// show the confirmation.
			switch {
			case tile.IsOasis && d.Mission == missionReinforce:
				fail("You can't reinforce this village/oasis")
				return
			case tile.IsOasis && d.Mission == missionAttack:
				fail("You can't attack this village/oasis with normal attack")
				return
			case d.Mission < missionReinforce || d.Mission > missionRaid:
				fail("Invalid attack type.")
				return
			}
			total := int64(0)
			for tt, n := range troops {
				if n > d.Village.Troops[tt] {
					fail("You can't send more units than you have")
					return
				}
				total += n
			}
			if total == 0 {
				fail("You need to select min. one troop")
				return
			}
			if tile.Occupied && tile.VillageID == d.Village.VillageID {
				fail("You cannot send troops to the village they are in")
				return
			}
			// Only scouts, and not a reinforcement: a scouting mission
			// (attack.tpl:17-24); an oasis has nothing to scout.
			if onlyScouts(troops) && d.Mission != missionReinforce && !tile.IsOasis {
				d.Mission = missionScout
			}
			d.Confirm = confirmOf(d.Village, tile, d.Mission, counts, troops)
			render(w, r, d)
			return
		}

		// The confirmation's submit: send.
		cmd := send_troops.Command{
			WorldID:         d.Village.WorldID,
			VillageID:       d.Village.VillageID,
			PlayerID:        d.Village.PlayerID,
			TargetVillageID: tile.VillageID,
			Target:          tile.Coordinate,
			Troops:          troops,
			MovementType:    movementOf(d.Mission),
			Distance:        world.Distance(d.Village.Coordinate, tile.Coordinate, tile.Size),
			CurrentTick:     d.Village.CurrentTick,
		}
		if tile.IsOasis {
			cmd.TargetVillageID, cmd.TargetIsOasis = tile.OasisID, true
		}
		if d.Mission == missionScout {
			option, _ := strconv.Atoi(r.FormValue("spy"))
			cmd.ScoutOption = support.ScoutOption(option)
		}
		if d.Mission == missionAttack {
			ctar1, _ := strconv.Atoi(r.FormValue("ctar1"))
			cmd.CatapultTarget = support.BuildingType(ctar1)
			if second := r.FormValue("ctar2"); second != "" && second != "-" {
				ctar2, _ := strconv.Atoi(second)
				cmd.CatapultTarget2, cmd.TwoCatapultRows = support.BuildingType(ctar2), true
			}
		}
		res, err := commandBus.Dispatch(r.Context(), cmd)
		if err != nil {
			fail(rootCause(err).Error())
			return
		}
		if err := infra.WaitForProjectionAt(r.Context(), village_overview.ProjectionName, res.GlobalPosition); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/"+d.WorldID+"/build?id="+strconv.Itoa(rallyPointSlot(d.Village)), http.StatusFound)
	})
	return r
}

// parseTroops reads the legacy t1..t10 inputs, numbered within the
// tribe (units_<tribe>.tpl), as the counts by index and as troops.
func parseTroops(r *http.Request, tribe support.Tribe) ([11]int64, support.Troops) {
	var counts [11]int64
	troops := make(support.Troops)
	units := tribeUnits(tribe)
	for i := 1; i <= 10 && i <= len(units); i++ {
		n, _ := strconv.ParseInt(strings.TrimSpace(r.FormValue("t"+strconv.Itoa(i))), 10, 64)
		if n > 0 {
			counts[i] = n
			troops[units[i-1]] = n
		}
	}
	return counts, troops
}

func onlyScouts(troops support.Troops) bool {
	any := false
	for tt, n := range troops {
		if n <= 0 {
			continue
		}
		if !support.IsScout(tt) {
			return false
		}
		any = true
	}
	return any
}

func movementOf(mission int) support.MovementType {
	switch mission {
	case missionScout:
		return support.MovementSpy
	case missionReinforce:
		return support.MovementReinforce
	case missionAttack:
		return support.MovementAttack
	case missionRaid:
		return support.MovementRaid
	}
	return support.MovementType("")
}

// confirmOf is what the confirmation shows: the target, the units, the
// options the mission has, and the arrival as send_troops will schedule
// it.
func confirmOf(v *village_overview.Village, tile *world_map.TileReadModel, mission int, counts [11]int64, troops support.Troops) *confirmData {
	c := &confirmData{Mission: mission, Tile: tile, Counts: counts, Troops: troops, TargetName: tile.Village, Owner: tile.Owner}
	if tile.IsOasis {
		c.TargetName, c.Owner = support.OasisName, "Nature"
	}
	for tt, n := range troops {
		if n > 0 && support.IsCatapult(tt) {
			c.Catapults += int(n)
		}
	}
	distance := world.Distance(v.Coordinate, tile.Coordinate, tile.Size)
	seconds := send_troops.TravelSeconds(distance, support.SlowestSpeed(troops), v.TypeLevel(support.TournamentSquare))
	c.Seconds = support.SecondsOf(support.TicksFor(seconds, v.Speed))
	return c
}

func rallyPointSlot(v *village_overview.Village) int {
	for s := 1; s <= village_overview.MaxSlot; s++ {
		if v.Slots[s].Type == support.RallyPoint {
			return s
		}
	}
	return support.RallyPointSlot
}

// rootCause strips the dispatch and handler wrapping from a refused
// command, leaving the business rule the page shows.
func rootCause(err error) error {
	for {
		inner := errors.Unwrap(err)
		if inner == nil {
			return err
		}
		err = inner
	}
}

var _ = villageui.NewTimers
