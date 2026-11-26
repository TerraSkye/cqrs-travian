// Package build is the build page of one slot of the active village: what
// stands there and what the next level costs, with the action that queues
// the upgrade through queue_building.
package build

import (
	"context"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/cancel_building"
	"cqrs-travian/engine/slices/culture_points"
	"cqrs-travian/engine/slices/demolish_building"
	"cqrs-travian/engine/slices/found_village"
	"cqrs-travian/engine/slices/hold_celebration"
	"cqrs-travian/engine/slices/player_villages"
	"cqrs-travian/engine/slices/queue_building"
	"cqrs-travian/engine/slices/queue_troops"
	"cqrs-travian/engine/slices/send_resources"
	"cqrs-travian/engine/slices/send_troops"
	"cqrs-travian/engine/slices/start_research"
	"cqrs-travian/engine/slices/start_troop_upgrade"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/world"
	"errors"
	"net/http"
	"strconv"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

// MakeHttpHandler serves GET /build?id=<slot>, handles POST /build, which
// queues the upgrade of the slot in the form, and POST /build/cancel, which
// cancels the queued job in the form; both send the player back to the
// village page the slot belongs to. POST /build/demolish starts tearing
// down the building in the form from the Main Building page, and POST
// /build/train queues the troops in the form at a training building. POST
// /build/research starts a research at the Academy and POST
// /build/upgrade-troops a weapon or armour upgrade at a smithy. POST
// /build/found sends settlers from the Residence or Palace to found a
// village at the coordinate in the form.
func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus, commandBus *cqrs.CommandBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
	getTile := cqrs.NewQueryGateway[world_map.TileQuery, *world_map.TileReadModel](queryBus)
	getCulture := cqrs.NewQueryGateway[culture_points.Query, *culture_points.ReadModel](queryBus)
	getVillages := cqrs.NewQueryGateway[player_villages.Query, *player_villages.ReadModel](queryBus)

	// load reads the session and the active village behind the request;
	// Village stays nil for a session without one.
	load := func(ctx context.Context, worldID string) (pageData, error) {
		session, err := getSession(ctx, active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(ctx)})
		if err != nil {
			return pageData{}, err
		}
		d := pageData{WorldID: worldID, Username: session.Username}
		village, err := getVillage(ctx, village_overview.Query{VillageID: session.ActiveVillageID})
		switch {
		case err == nil:
			d.Village = village.Data
		case !errors.Is(err, village_overview.ErrVillageNotFound):
			return d, err
		}
		if d.Village != nil {
			// The player's culture points and villages, for the Residence
			// page and for founding.
			if cp, err := getCulture(ctx, culture_points.Query{PlayerID: d.Village.PlayerID}); err == nil {
				d.Culture.Total, d.Culture.PerDay = cp.Total, cp.PerDay
			}
			if list, err := getVillages(ctx, player_villages.Query{PlayerID: d.Village.PlayerID}); err == nil {
				d.Culture.Villages = len(list.Data)
			}
		}
		return d, nil
	}

	render := func(w http.ResponseWriter, r *http.Request, d pageData) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page(d).Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}

	r.Methods("GET").Path("/build").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Slot, _ = strconv.Atoi(r.URL.Query().Get("id"))
		render(w, r, d)
	})

	r.Methods("POST").Path("/build").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Slot, _ = strconv.Atoi(r.FormValue("id"))
		if d.Village == nil || d.Slot < 1 || d.Slot > village_overview.MaxSlot {
			render(w, r, d)
			return
		}

		// An occupied slot upgrades what stands there; an empty site
		// takes the building chosen in the form.
		buildingType := d.Village.Slots[d.Slot].Type
		if buildingType == 0 {
			chosen, _ := strconv.Atoi(r.FormValue("building_type"))
			buildingType = support.BuildingType(chosen)
		}
		res, err := commandBus.Dispatch(r.Context(), queue_building.Command{
			WorldID:      d.Village.WorldID,
			VillageID:    d.Village.VillageID,
			PlayerID:     d.Village.PlayerID,
			QueueID:      uuid.New(),
			Slot:         d.Slot,
			BuildingType: buildingType,
		})
		if err != nil {
			d.Error = rootCause(err).Error()
			render(w, r, d)
			return
		}

		// Show the job on the village page: wait for the read model to
		// have the events the command appended.
		if err := infra.WaitForProjectionAt(r.Context(), village_overview.ProjectionName, res.GlobalPosition); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		back := "/dorf1"
		if d.Slot > village_overview.ResourceFieldSlots {
			back = "/dorf2"
		}
		http.Redirect(w, r, "/"+d.WorldID+back, http.StatusFound)
	})

	r.Methods("POST").Path("/build/cancel").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		queueID, err := uuid.Parse(r.FormValue("queue_id"))
		if d.Village == nil || err != nil {
			http.Redirect(w, r, "/"+d.WorldID+"/dorf1", http.StatusFound)
			return
		}
		back := "/dorf1"
		for _, job := range d.Village.Queue {
			if job.QueueID == queueID && job.Slot > village_overview.ResourceFieldSlots {
				back = "/dorf2"
			}
		}

		res, err := commandBus.Dispatch(r.Context(), cancel_building.Command{
			WorldID:   d.Village.WorldID,
			VillageID: d.Village.VillageID,
			PlayerID:  d.Village.PlayerID,
			QueueID:   queueID,
		})
		if err != nil {
			http.Error(w, rootCause(err).Error(), http.StatusConflict)
			return
		}
		if err := infra.WaitForProjectionAt(r.Context(), village_overview.ProjectionName, res.GlobalPosition); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/"+d.WorldID+back, http.StatusFound)
	})

	r.Methods("POST").Path("/build/demolish").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		slot, _ := strconv.Atoi(r.FormValue("slot"))
		d.Slot = mainBuildingSlot(d.Village)
		if d.Village == nil {
			render(w, r, d)
			return
		}

		res, err := commandBus.Dispatch(r.Context(), demolish_building.DemolishBuildingCommand{
			WorldID:   d.Village.WorldID,
			VillageID: d.Village.VillageID,
			PlayerID:  d.Village.PlayerID,
			Slot:      slot,
		})
		if err != nil {
			d.Error = rootCause(err).Error()
			render(w, r, d)
			return
		}
		if err := infra.WaitForProjectionAt(r.Context(), village_overview.ProjectionName, res.GlobalPosition); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/"+d.WorldID+"/build?id="+strconv.Itoa(d.Slot), http.StatusFound)
	})

	r.Methods("POST").Path("/build/demolish/cancel").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		demolitionID, err := uuid.Parse(r.FormValue("demolition_id"))
		d.Slot = mainBuildingSlot(d.Village)
		if d.Village == nil || err != nil {
			render(w, r, d)
			return
		}
		res, err := commandBus.Dispatch(r.Context(), demolish_building.CancelDemolitionCommand{
			WorldID:      d.Village.WorldID,
			VillageID:    d.Village.VillageID,
			PlayerID:     d.Village.PlayerID,
			DemolitionID: demolitionID,
		})
		if err != nil {
			d.Error = rootCause(err).Error()
			render(w, r, d)
			return
		}
		if err := infra.WaitForProjectionAt(r.Context(), village_overview.ProjectionName, res.GlobalPosition); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/"+d.WorldID+"/build?id="+strconv.Itoa(d.Slot), http.StatusFound)
	})

	r.Methods("POST").Path("/build/train").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Slot, _ = strconv.Atoi(r.FormValue("id"))
		if d.Village == nil || d.Slot < 1 || d.Slot > village_overview.MaxSlot {
			render(w, r, d)
			return
		}

		// One command per unit type with an amount; the first refusal
		// stops the rest and is shown.
		var last cqrs.AppendResult
		for _, o := range d.Village.TrainOptions(d.Slot) {
			amount, _ := strconv.Atoi(r.FormValue("t" + strconv.Itoa(int(o.Type))))
			if amount <= 0 {
				continue
			}
			res, err := commandBus.Dispatch(r.Context(), queue_troops.Command{
				WorldID:      d.Village.WorldID,
				VillageID:    d.Village.VillageID,
				PlayerID:     d.Village.PlayerID,
				TroopType:    o.Type,
				Amount:       amount,
				BuildingSlot: d.Slot,
			})
			if err != nil {
				d.Error = rootCause(err).Error()
				render(w, r, d)
				return
			}
			last = res
		}
		if last.GlobalPosition > 0 {
			if err := infra.WaitForProjectionAt(r.Context(), village_overview.ProjectionName, last.GlobalPosition); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		http.Redirect(w, r, "/"+d.WorldID+"/build?id="+strconv.Itoa(d.Slot), http.StatusFound)
	})

	// back returns the player to the page of the slot the form came from,
	// once the read model has the command's events.
	back := func(w http.ResponseWriter, r *http.Request, d pageData, res cqrs.AppendResult) {
		if err := infra.WaitForProjectionAt(r.Context(), village_overview.ProjectionName, res.GlobalPosition); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/"+d.WorldID+"/build?id="+strconv.Itoa(d.Slot), http.StatusFound)
	}

	r.Methods("POST").Path("/build/research").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Slot, _ = strconv.Atoi(r.FormValue("id"))
		troopType, _ := strconv.Atoi(r.FormValue("troop_type"))
		if d.Village == nil {
			render(w, r, d)
			return
		}
		res, err := commandBus.Dispatch(r.Context(), start_research.Command{
			WorldID:     d.Village.WorldID,
			VillageID:   d.Village.VillageID,
			PlayerID:    d.Village.PlayerID,
			TroopType:   support.TroopType(troopType),
			CurrentTick: d.Village.CurrentTick,
		})
		if err != nil {
			d.Error = rootCause(err).Error()
			render(w, r, d)
			return
		}
		back(w, r, d, res)
	})

	r.Methods("POST").Path("/build/upgrade-troops").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Slot, _ = strconv.Atoi(r.FormValue("id"))
		troopType, _ := strconv.Atoi(r.FormValue("troop_type"))
		if d.Village == nil {
			render(w, r, d)
			return
		}
		res, err := commandBus.Dispatch(r.Context(), start_troop_upgrade.Command{
			WorldID:     d.Village.WorldID,
			VillageID:   d.Village.VillageID,
			PlayerID:    d.Village.PlayerID,
			TroopType:   support.TroopType(troopType),
			UpgradeType: support.SmithyUpgradeType(r.FormValue("upgrade_type")),
			CurrentTick: d.Village.CurrentTick,
		})
		if err != nil {
			d.Error = rootCause(err).Error()
			render(w, r, d)
			return
		}
		back(w, r, d, res)
	})

	r.Methods("POST").Path("/build/found").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if d.Village == nil {
			render(w, r, d)
			return
		}
		d.Slot = slotOf(d.Village, support.Residence, support.Palace)
		x, errX := strconv.Atoi(r.FormValue("x"))
		y, errY := strconv.Atoi(r.FormValue("y"))
		if errX != nil || errY != nil {
			d.Error = "The target needs an x and a y coordinate."
			render(w, r, d)
			return
		}
		tile, err := getTile(r.Context(), world_map.TileQuery{WorldID: d.Village.WorldID, X: x, Y: y})
		if err != nil {
			d.Error = err.Error()
			render(w, r, d)
			return
		}
		switch {
		case !tile.IsVillage:
			d.Error = "Settlers can only found a village on a village tile, not an oasis."
		case tile.Occupied:
			d.Error = "A village already stands there."
		}
		if d.Error != "" {
			render(w, r, d)
			return
		}
		res, err := commandBus.Dispatch(r.Context(), found_village.Command{
			WorldID:       d.Village.WorldID,
			VillageID:     d.Village.VillageID,
			PlayerID:      d.Village.PlayerID,
			NewVillageID:  uuid.New(),
			Target:        tile.Coordinate,
			Distance:      world.Distance(d.Village.Coordinate, tile.Coordinate, tile.Size),
			CulturePoints: d.Culture.Total,
			Villages:      d.Culture.Villages,
			CurrentTick:   d.Village.CurrentTick,
		})
		if err != nil {
			d.Error = rootCause(err).Error()
			render(w, r, d)
			return
		}
		back(w, r, d, res)
	})

	r.Methods("POST").Path("/build/celebrate").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Slot, _ = strconv.Atoi(r.FormValue("id"))
		if d.Village == nil {
			render(w, r, d)
			return
		}
		res, err := commandBus.Dispatch(r.Context(), hold_celebration.Command{
			WorldID:     d.Village.WorldID,
			VillageID:   d.Village.VillageID,
			PlayerID:    d.Village.PlayerID,
			Type:        support.CelebrationType(r.FormValue("type")),
			CurrentTick: d.Village.CurrentTick,
		})
		if err != nil {
			d.Error = rootCause(err).Error()
			render(w, r, d)
			return
		}
		back(w, r, d, res)
	})

	r.Methods("POST").Path("/build/send-resources").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Slot, _ = strconv.Atoi(r.FormValue("id"))
		if d.Village == nil {
			render(w, r, d)
			return
		}
		var amounts support.Resources
		for i := range amounts {
			n, _ := strconv.ParseInt(r.FormValue("r"+strconv.Itoa(i+1)), 10, 64)
			amounts[i] = n
		}
		x, errX := strconv.Atoi(r.FormValue("x"))
		y, errY := strconv.Atoi(r.FormValue("y"))
		if errX != nil || errY != nil {
			d.Error = "No coordinates selected."
			render(w, r, d)
			return
		}
		tile, err := getTile(r.Context(), world_map.TileQuery{WorldID: d.Village.WorldID, X: x, Y: y})
		if err != nil {
			d.Error = err.Error()
			render(w, r, d)
			return
		}
		if !tile.Occupied {
			d.Error = "There is no village at these coordinates."
			render(w, r, d)
			return
		}
		res, err := commandBus.Dispatch(r.Context(), send_resources.Command{
			WorldID:     d.Village.WorldID,
			VillageID:   d.Village.VillageID,
			PlayerID:    d.Village.PlayerID,
			ToVillageID: tile.VillageID,
			Resources:   amounts,
			Distance:    world.Distance(d.Village.Coordinate, tile.Coordinate, tile.Size),
			CurrentTick: d.Village.CurrentTick,
		})
		if err != nil {
			d.Error = rootCause(err).Error()
			render(w, r, d)
			return
		}
		back(w, r, d, res)
	})

	r.Methods("POST").Path("/build/send-troops").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Slot, _ = strconv.Atoi(r.FormValue("id"))
		if d.Village == nil {
			render(w, r, d)
			return
		}
		troops := make(support.Troops)
		for t := support.Legionnaire; t <= support.GaulSettler; t++ {
			if n, _ := strconv.ParseInt(r.FormValue("t"+strconv.Itoa(int(t))), 10, 64); n > 0 {
				troops[t] = n
			}
		}
		x, errX := strconv.Atoi(r.FormValue("x"))
		y, errY := strconv.Atoi(r.FormValue("y"))
		if errX != nil || errY != nil {
			d.Error = "No coordinates selected."
			render(w, r, d)
			return
		}
		tile, err := getTile(r.Context(), world_map.TileQuery{WorldID: d.Village.WorldID, X: x, Y: y})
		if err != nil {
			d.Error = err.Error()
			render(w, r, d)
			return
		}
		if !tile.Occupied {
			d.Error = "There is no village at these coordinates."
			render(w, r, d)
			return
		}
		target, _ := strconv.Atoi(r.FormValue("catapult_target"))
		res, err := commandBus.Dispatch(r.Context(), send_troops.Command{
			WorldID:         d.Village.WorldID,
			VillageID:       d.Village.VillageID,
			PlayerID:        d.Village.PlayerID,
			TargetVillageID: tile.VillageID,
			Target:          tile.Coordinate,
			Troops:          troops,
			MovementType:    support.MovementType(r.FormValue("c")),
			CatapultTarget:  support.BuildingType(target),
			Distance:        world.Distance(d.Village.Coordinate, tile.Coordinate, tile.Size),
			CurrentTick:     d.Village.CurrentTick,
		})
		if err != nil {
			d.Error = rootCause(err).Error()
			render(w, r, d)
			return
		}
		back(w, r, d, res)
	})

	return r
}

// slotOf is the slot of the first of the building types in the village,
// or 0.
func slotOf(v *village_overview.Village, types ...support.BuildingType) int {
	for _, t := range types {
		for s := 1; s <= village_overview.MaxSlot; s++ {
			if v.Slots[s].Type == t {
				return s
			}
		}
	}
	return 0
}

// mainBuildingSlot is where the village's Main Building stands, to return
// to its page; the default slot when the village has none.
func mainBuildingSlot(v *village_overview.Village) int {
	if v != nil {
		for s := 1; s <= village_overview.MaxSlot; s++ {
			if v.Slots[s].Type == support.MainBuilding {
				return s
			}
		}
	}
	return support.MainBuildingSlot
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
