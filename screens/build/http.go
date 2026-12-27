// Package build is the build page of one slot of the active village: what
// stands there and what the next level costs, with the action that queues
// the upgrade through queue_building.
package build

import (
	"context"
	"cqrs-travian/engine/slices/accept_trade_offer"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/cancel_building"
	"cqrs-travian/engine/slices/create_trade_offer"
	"cqrs-travian/engine/slices/culture_points"
	"cqrs-travian/engine/slices/demolish_building"
	"cqrs-travian/engine/slices/found_village"
	"cqrs-travian/engine/slices/hold_celebration"
	"cqrs-travian/engine/slices/player_alliance"
	"cqrs-travian/engine/slices/player_villages"
	"cqrs-travian/engine/slices/queue_building"
	"cqrs-travian/engine/slices/queue_troops"
	"cqrs-travian/engine/slices/send_resources"
	sendui "cqrs-travian/engine/slices/send_resources/ui"
	"cqrs-travian/engine/slices/send_troops"
	"cqrs-travian/engine/slices/start_research"
	"cqrs-travian/engine/slices/start_troop_upgrade"
	"cqrs-travian/engine/slices/trade_offers"
	tradeui "cqrs-travian/engine/slices/trade_offers/ui"
	"cqrs-travian/engine/slices/village_overview"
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

// MakeHttpHandler serves GET /build?id=<slot>, handles POST /build, which
// queues the upgrade of the slot in the form, and POST /build/cancel, which
// cancels the queued job in the form; both send the player back to the
// village page the slot belongs to. POST /build/demolish starts tearing
// down the building in the form from the Main Building page, and POST
// /build/train queues the troops in the form at a training building. POST
// /build/research starts a research at the Academy and POST
// /build/upgrade-troops a weapon or armour upgrade at a smithy. POST
// /build/found sends settlers from the Residence or Palace to found a
// village at the coordinate in the form. POST /build/send-troops is the
// direct send kept for scripts; players send from the a2b page.
func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus, commandBus *cqrs.CommandBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
	getTile := cqrs.NewQueryGateway[world_map.TileQuery, *world_map.TileReadModel](queryBus)
	getByName := cqrs.NewQueryGateway[world_map.VillageByNameQuery, *world_map.VillageByNameReadModel](queryBus)
	getCulture := cqrs.NewQueryGateway[culture_points.Query, *culture_points.ReadModel](queryBus)
	getVillages := cqrs.NewQueryGateway[player_villages.Query, *player_villages.ReadModel](queryBus)
	getMembership := cqrs.NewQueryGateway[player_alliance.Query, *player_alliance.ReadModel](queryBus)
	getAlliance := cqrs.NewQueryGateway[alliances.Query, *alliances.ReadModel](queryBus)
	getInvitations := cqrs.NewQueryGateway[alliances.InvitationsQuery, *alliances.InvitationsReadModel](queryBus)
	getOffers := cqrs.NewQueryGateway[trade_offers.Query, *trade_offers.ReadModel](queryBus)
	getOwn := cqrs.NewQueryGateway[trade_offers.OwnQuery, *trade_offers.OwnReadModel](queryBus)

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
				d.Villages = list.Data
			}
			// The player's alliance, for the Embassy page and the
			// alliance-only offers; the invitations for the Embassy's join
			// table (18.tpl).
			if me, err := getMembership(ctx, player_alliance.Query{PlayerID: d.Village.PlayerID}); err == nil && me.Member {
				d.AllianceID = me.AllianceID
				if a, err := getAlliance(ctx, alliances.Query{AllianceID: me.AllianceID}); err == nil {
					d.Alliance = a.Data
				}
			} else if inv, err := getInvitations(ctx, alliances.InvitationsQuery{PlayerID: d.Village.PlayerID}); err == nil {
				d.Invitations = inv.Data
			}
		}
		return d, nil
	}

	// viewerOf is the village as the trade offers read model sizes the
	// offers up for it: stock, merchants and alliance side-loaded.
	viewerOf := func(d *pageData) trade_offers.Viewer {
		v := d.Village
		return trade_offers.Viewer{
			VillageID:          v.VillageID,
			Coordinate:         v.Coordinate,
			Tribe:              v.Tribe,
			AllianceID:         d.AllianceID,
			Stock:              v.Resources,
			MerchantsAvailable: v.MerchantsAvailable(),
			MerchantCapacity:   v.MerchantCapacity(),
		}
	}

	// tradersOf lists the village's merchants on the move as 17.tpl did:
	// those coming, its own on their way and its own returning, each with
	// the other village, its player and when they arrive.
	tradersOf := func(ctx context.Context, v *village_overview.Village) sendui.Traders {
		other := func(villageID uuid.UUID, at int64, carried support.Resources) sendui.Trader {
			tr := sendui.Trader{Seconds: support.SecondsOf(max(at-v.CurrentTick, 0)), Resources: carried}
			if o, err := getVillage(ctx, village_overview.Query{VillageID: villageID}); err == nil {
				tr.PlayerID, tr.Village = o.Data.PlayerID, o.Data.Name
				if tile, err := getTile(ctx, world_map.TileQuery{WorldID: v.WorldID, X: o.Data.Coordinate.X(), Y: o.Data.Coordinate.Y()}); err == nil {
					tr.TileID, tr.PlayerName = tile.TileID, tile.Owner
				}
			}
			return tr
		}
		var out sendui.Traders
		for _, sh := range v.Incoming {
			out.Coming = append(out.Coming, other(sh.FromVillageID, sh.ArrivalTick, sh.Resources))
		}
		for _, sh := range v.Outgoing {
			if sh.Delivered {
				out.Returning = append(out.Returning, other(sh.ToVillageID, sh.ReturnTick, sh.Resources))
			} else {
				out.OnTheWay = append(out.OnTheWay, other(sh.ToVillageID, sh.ArrivalTick, sh.Resources))
			}
		}
		return out
	}

	// loadMarket fills the Marketplace's trade tabs: the offers the
	// village may accept, its own, and its merchants.
	loadMarket := func(ctx context.Context, d *pageData) error {
		own, err := getOwn(ctx, trade_offers.OwnQuery{VillageID: d.Village.VillageID})
		if err != nil {
			return err
		}
		d.Own = own.Offers
		d.Merchants = tradeui.Merchants{Available: d.Village.MerchantsAvailable(), Total: d.Village.Merchants(), InAlliance: d.AllianceID != uuid.Nil}
		offers, err := getOffers(ctx, trade_offers.Query{WorldID: d.Village.WorldID, Viewer: viewerOf(d)})
		if err != nil {
			return err
		}
		d.Offers = offers.Offers
		d.Traders = tradersOf(ctx, d.Village)
		return nil
	}

	isMarket := func(d pageData) bool {
		return d.Village != nil && d.Slot >= 1 && d.Slot <= village_overview.MaxSlot && d.Village.Slots[d.Slot].Type == support.Marketplace
	}

	render := func(w http.ResponseWriter, r *http.Request, d pageData) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page(d).Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}

	// callBack is the Rally Point's abort link (build.php:215-231): it
	// calls the party back if it still can be, and like PHP shows the
	// Rally Point again either way.
	callBack := func(w http.ResponseWriter, r *http.Request, d pageData, moveID string) {
		back := "/" + d.WorldID + "/build?id=" + strconv.Itoa(d.Slot)
		movementID, err := uuid.Parse(moveID)
		if d.Village == nil || err != nil {
			http.Redirect(w, r, back, http.StatusFound)
			return
		}
		res, err := commandBus.Dispatch(r.Context(), send_troops.CancelCommand{
			WorldID:     d.Village.WorldID,
			VillageID:   d.Village.VillageID,
			MovementID:  movementID,
			PlayerID:    d.Village.PlayerID,
			CurrentTick: d.Village.CurrentTick,
		})
		if err == nil {
			if err := infra.WaitForProjectionAt(r.Context(), village_overview.ProjectionName, res.GlobalPosition); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		http.Redirect(w, r, back, http.StatusFound)
	}

	r.Methods("GET").Path("/build").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Slot, _ = strconv.Atoi(r.URL.Query().Get("id"))
		d.Tab, _ = strconv.Atoi(r.URL.Query().Get("t"))
		d.OfferFrom, _ = strconv.Atoi(r.URL.Query().Get("u"))
		if q := r.URL.Query(); q.Get("mode") == "troops" && q.Get("cancel") == "1" {
			callBack(w, r, d, q.Get("moveid"))
			return
		}
		if isMarket(d) {
			if err := loadMarket(r.Context(), &d); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		render(w, r, d)
	})

	// settleTrade waits for the read models the Marketplace shows to have
	// the command's events, then sends the player to the tab.
	settleTrade := func(w http.ResponseWriter, r *http.Request, d pageData, res cqrs.AppendResult, tab string) {
		for _, name := range []string{village_overview.ProjectionName, trade_offers.ProjectionName} {
			if err := infra.WaitForProjectionAt(r.Context(), name, res.GlobalPosition); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		http.Redirect(w, r, "/"+d.WorldID+"/build?id="+strconv.Itoa(d.Slot)+tab, http.StatusFound)
	}

	// failTrade shows the Marketplace tab again with the rule that refused
	// the command.
	failTrade := func(w http.ResponseWriter, r *http.Request, d pageData, tab int, err error) {
		d.Tab, d.Error = tab, rootCause(err).Error()
		if isMarket(d) {
			_ = loadMarket(r.Context(), &d)
		}
		render(w, r, d)
	}

	// POST /build/create-offer: the "Offer" tab's form (17_2.tpl: m1/rid1
	// offered, m2/rid2 wanted, d1/d2 the maximum transport time, ally).
	r.Methods("POST").Path("/build/create-offer").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Slot, _ = strconv.Atoi(r.FormValue("id"))
		d.Tab = tradeui.TabOffer
		if d.Village == nil {
			render(w, r, d)
			return
		}
		m1, _ := strconv.ParseInt(r.FormValue("m1"), 10, 64)
		m2, _ := strconv.ParseInt(r.FormValue("m2"), 10, 64)
		rid1, _ := strconv.Atoi(r.FormValue("rid1"))
		rid2, _ := strconv.Atoi(r.FormValue("rid2"))
		maxHours := 0
		if r.FormValue("d1") == "1" {
			maxHours, _ = strconv.Atoi(r.FormValue("d2"))
		}
		res, err := commandBus.Dispatch(r.Context(), create_trade_offer.Command{
			WorldID:         d.Village.WorldID,
			VillageID:       d.Village.VillageID,
			PlayerID:        d.Village.PlayerID,
			Offered:         rid1 - 1,
			OfferedAmount:   m1,
			Wanted:          rid2 - 1,
			WantedAmount:    m2,
			MaxHours:        maxHours,
			AllianceOnly:    r.FormValue("ally") == "1",
			AllianceID:      d.AllianceID,
			CurrentTick:     d.Village.CurrentTick,
			ProductionBonus: d.Village.Bonus,
		})
		if err != nil {
			failTrade(w, r, d, tradeui.TabOffer, err)
			return
		}
		settleTrade(w, r, d, res, "&t=2")
	})

	// POST /build/delete-offer: the delete icon of an own offer (Market.php:51).
	r.Methods("POST").Path("/build/delete-offer").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Slot, _ = strconv.Atoi(r.FormValue("id"))
		d.Tab = tradeui.TabOffer
		if d.Village == nil {
			render(w, r, d)
			return
		}
		offerID, _ := uuid.Parse(r.FormValue("offer"))
		res, err := commandBus.Dispatch(r.Context(), create_trade_offer.CancelCommand{
			WorldID:     d.Village.WorldID,
			VillageID:   d.Village.VillageID,
			PlayerID:    d.Village.PlayerID,
			OfferID:     offerID,
			CurrentTick: d.Village.CurrentTick,
		})
		if err != nil {
			failTrade(w, r, d, tradeui.TabOffer, err)
			return
		}
		settleTrade(w, r, d, res, "&t=2")
	})

	// POST /build/accept-offer: the "Buy" tab's accept link. The command
	// runs on the offering village's stream with this village's figures
	// side-loaded; the listing carries the offerer and the distance.
	r.Methods("POST").Path("/build/accept-offer").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Slot, _ = strconv.Atoi(r.FormValue("id"))
		d.Tab = tradeui.TabBuy
		if d.Village == nil {
			render(w, r, d)
			return
		}
		offerID, _ := uuid.Parse(r.FormValue("offer"))
		viewer := viewerOf(&d)
		rm, err := getOffers(r.Context(), trade_offers.Query{WorldID: d.Village.WorldID, Viewer: viewer})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var listing *trade_offers.Listing
		for i := range rm.Offers {
			if rm.Offers[i].OfferID == offerID {
				listing = &rm.Offers[i]
			}
		}
		if listing == nil {
			failTrade(w, r, d, tradeui.TabBuy, errors.New("Invalid offer"))
			return
		}
		res, err := commandBus.Dispatch(r.Context(), accept_trade_offer.Command{
			WorldID:                    d.Village.WorldID,
			VillageID:                  listing.VillageID,
			OfferID:                    offerID,
			AcceptingVillageID:         d.Village.VillageID,
			AcceptingPlayerID:          d.Village.PlayerID,
			AcceptingTribe:             d.Village.Tribe,
			AcceptorStock:              d.Village.Resources,
			AcceptorMerchantsAvailable: viewer.MerchantsAvailable,
			AcceptorMerchantCapacity:   d.Village.MerchantCapacity(),
			AcceptorAllianceID:         d.AllianceID,
			Distance:                   listing.Distance,
			CurrentTick:                d.Village.CurrentTick,
		})
		if err != nil {
			failTrade(w, r, d, tradeui.TabBuy, err)
			return
		}
		settleTrade(w, r, d, res, "")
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
			WorldID:         d.Village.WorldID,
			VillageID:       d.Village.VillageID,
			PlayerID:        d.Village.PlayerID,
			QueueID:         uuid.New(),
			Slot:            d.Slot,
			BuildingType:    buildingType,
			CurrentTick:     d.Village.CurrentTick,
			ProductionBonus: d.Village.Bonus,
			Plus:            d.Village.Plus,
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
			WorldID:     d.Village.WorldID,
			VillageID:   d.Village.VillageID,
			PlayerID:    d.Village.PlayerID,
			QueueID:     queueID,
			CurrentTick: d.Village.CurrentTick,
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
				WorldID:         d.Village.WorldID,
				VillageID:       d.Village.VillageID,
				PlayerID:        d.Village.PlayerID,
				TroopType:       o.Type,
				Amount:          amount,
				BuildingSlot:    d.Slot,
				CurrentTick:     d.Village.CurrentTick,
				ProductionBonus: d.Village.Bonus,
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
			WorldID:         d.Village.WorldID,
			VillageID:       d.Village.VillageID,
			PlayerID:        d.Village.PlayerID,
			TroopType:       support.TroopType(troopType),
			CurrentTick:     d.Village.CurrentTick,
			ProductionBonus: d.Village.Bonus,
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
			WorldID:         d.Village.WorldID,
			VillageID:       d.Village.VillageID,
			PlayerID:        d.Village.PlayerID,
			TroopType:       support.TroopType(troopType),
			UpgradeType:     support.SmithyUpgradeType(r.FormValue("upgrade_type")),
			CurrentTick:     d.Village.CurrentTick,
			ProductionBonus: d.Village.Bonus,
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
			WorldID:         d.Village.WorldID,
			VillageID:       d.Village.VillageID,
			PlayerID:        d.Village.PlayerID,
			Type:            support.CelebrationType(r.FormValue("type")),
			CurrentTick:     d.Village.CurrentTick,
			ProductionBonus: d.Village.Bonus,
		})
		if err != nil {
			d.Error = rootCause(err).Error()
			render(w, r, d)
			return
		}
		back(w, r, d, res)
	})

	// POST /build/send-resources: the send tab (17.tpl) in two steps. The
	// form (ft=check) names the amounts and the target, by village name or
	// coordinates; the check shows the target, its player, the travel time
	// and the merchants it takes. Its OK (ft=mk1) sends them.
	r.Methods("POST").Path("/build/send-resources").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Slot, _ = strconv.Atoi(r.FormValue("id"))
		if !isMarket(d) {
			render(w, r, d)
			return
		}
		_ = loadMarket(r.Context(), &d)
		f := sendui.Form{DName: r.FormValue("dname"), X: r.FormValue("x"), Y: r.FormValue("y")}
		var amounts support.Resources
		for i := range amounts {
			f.R[i] = r.FormValue("r" + strconv.Itoa(i+1))
			n, _ := strconv.ParseInt(f.R[i], 10, 64)
			amounts[i] = max(n, 0)
		}
		fail := func(reason string) {
			f.Error = reason
			d.Send = f
			render(w, r, d)
		}

		// The target: the coordinates (the check carries the checked
		// tile's), else the village's name.
		var tile *world_map.TileReadModel
		x, errX := strconv.Atoi(f.X)
		y, errY := strconv.Atoi(f.Y)
		switch {
		case errX == nil && errY == nil:
			tile, _ = getTile(r.Context(), world_map.TileQuery{WorldID: d.Village.WorldID, X: x, Y: y})
		case strings.TrimSpace(f.DName) != "":
			if at, err := getByName(r.Context(), world_map.VillageByNameQuery{WorldID: d.Village.WorldID, Name: strings.TrimSpace(f.DName)}); err == nil && at.Found {
				tile, _ = getTile(r.Context(), world_map.TileQuery{WorldID: d.Village.WorldID, X: at.X, Y: at.Y})
			}
		}
		available := int64(d.Village.MerchantsAvailable()) * d.Village.MerchantCapacity()
		var sum int64
		for _, a := range amounts {
			sum += a
		}
		switch {
		case tile == nil || !tile.Occupied:
			fail(sendui.ErrNoTarget)
			return
		case tile.VillageID == d.Village.VillageID:
			fail(sendui.ErrSameVillage)
			return
		case sum == 0:
			fail(sendui.ErrNoResources)
			return
		case sum > available:
			fail(sendui.ErrTooFew)
			return
		}
		distance := world.Distance(d.Village.Coordinate, tile.Coordinate, tile.Size)

		if r.FormValue("ft") != "mk1" {
			target := &sendui.Target{
				TileID:     tile.TileID,
				Village:    tile.Village,
				X:          tile.Coordinate.X(),
				Y:          tile.Coordinate.Y(),
				PlayerName: tile.Owner,
				Seconds:    support.SecondsOf(support.TicksFor(send_resources.TravelSeconds(d.Village.Tribe, distance), d.Village.Speed)),
				Merchants:  sendui.MerchantsFor(amounts, d.Village.MerchantCapacity()),
			}
			if v, err := getVillage(r.Context(), village_overview.Query{VillageID: tile.VillageID}); err == nil {
				target.PlayerID = v.Data.PlayerID
			}
			f.Target, f.Amounts = target, amounts
			d.Send = f
			render(w, r, d)
			return
		}
		res, err := commandBus.Dispatch(r.Context(), send_resources.Command{
			WorldID:         d.Village.WorldID,
			VillageID:       d.Village.VillageID,
			PlayerID:        d.Village.PlayerID,
			ToVillageID:     tile.VillageID,
			Resources:       amounts,
			Distance:        distance,
			CurrentTick:     d.Village.CurrentTick,
			ProductionBonus: d.Village.Bonus,
		})
		if err != nil {
			fail(rootCause(err).Error())
			return
		}
		settleTrade(w, r, d, res, "")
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
		if !tile.Occupied && !tile.IsOasis {
			d.Error = "There is no village at these coordinates."
			render(w, r, d)
			return
		}
		// The legacy form: ctar1 the first catapult target, ctar2 the second
		// row ("-" for one row), spy the scouting option (1 resources, 2
		// defences); the command only reads them for the missions they
		// belong to.
		target, _ := strconv.Atoi(r.FormValue("catapult_target"))
		target2, twoRows := 0, false
		if second := r.FormValue("catapult_target2"); second != "" && second != "-" {
			target2, _ = strconv.Atoi(second)
			twoRows = true
		}
		mission := support.MovementType(r.FormValue("c"))
		var scoutOption support.ScoutOption
		if mission == support.MovementSpy {
			option, _ := strconv.Atoi(r.FormValue("scout_option"))
			scoutOption = support.ScoutOption(option)
		}
		cmd := send_troops.Command{
			WorldID:         d.Village.WorldID,
			VillageID:       d.Village.VillageID,
			PlayerID:        d.Village.PlayerID,
			TargetVillageID: tile.VillageID,
			Target:          tile.Coordinate,
			Troops:          troops,
			MovementType:    mission,
			CatapultTarget:  support.BuildingType(target),
			CatapultTarget2: support.BuildingType(target2),
			TwoCatapultRows: twoRows,
			ScoutOption:     scoutOption,
			Distance:        world.Distance(d.Village.Coordinate, tile.Coordinate, tile.Size),
			CurrentTick:     d.Village.CurrentTick,
		}
		if tile.IsOasis {
			cmd.TargetVillageID, cmd.TargetIsOasis = tile.OasisID, true
		}
		res, err := commandBus.Dispatch(r.Context(), cmd)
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
