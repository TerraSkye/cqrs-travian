// Package plus is the Plus menu (plus.php): the gold shop, the advantages,
// the Gold page with the Plus account, the production bonuses, finishing
// constructions and the NPC merchant, and the account statement (a2b2.php).
package plus

import (
	"context"
	"cqrs-travian/engine/slices/activate_plus"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/buy_gold"
	"cqrs-travian/engine/slices/finish_construction"
	"cqrs-travian/engine/slices/gold_balance"
	"cqrs-travian/engine/slices/npc_trade"
	"cqrs-travian/engine/slices/plus_features"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"errors"
	"net/http"
	"strconv"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

// MakeHttpHandler serves GET /plus?id=<tab> and handles POST /plus/buy
// (credits a shop package through buy_gold), POST /plus/activate
// (activate_plus for the feature in the form), POST /plus/finish
// (finish_construction for the active village) and POST /plus/npc
// (npc_trade with the distribution in the form).
func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus, commandBus *cqrs.CommandBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
	getGold := cqrs.NewQueryGateway[gold_balance.Query, *gold_balance.ReadModel](queryBus)
	getFeatures := cqrs.NewQueryGateway[plus_features.Query, *plus_features.ReadModel](queryBus)

	// load reads the session, the active village and, through it, the
	// player's gold and Plus features; Village stays nil for a session
	// without one.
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
			gold, err := getGold(ctx, gold_balance.Query{PlayerID: d.Village.PlayerID})
			if err != nil {
				return d, err
			}
			d.Gold = gold.Data
			features, err := getFeatures(ctx, plus_features.Query{PlayerID: d.Village.PlayerID})
			if err != nil {
				return d, err
			}
			d.Features = features.Data
			// The features' clock is the village's when the player has none yet.
			if d.Features.CurrentTick == 0 {
				d.Features.CurrentTick = d.Village.CurrentTick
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

	// settle waits for the read models the next page shows to have the
	// command's events, then sends the player to the tab.
	settle := func(w http.ResponseWriter, r *http.Request, d pageData, res cqrs.AppendResult, tab string) {
		for _, name := range []string{gold_balance.ProjectionName, plus_features.ProjectionName, village_overview.ProjectionName} {
			if err := infra.WaitForProjectionAt(r.Context(), name, res.GlobalPosition); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		http.Redirect(w, r, "/"+d.WorldID+"/plus"+tab, http.StatusFound)
	}

	r.Methods("GET").Path("/plus").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Tab = r.URL.Query().Get("id")
		if d.Tab == "1" {
			d.Tab = tabTariffs
		}
		d.Done = r.URL.Query().Has("c")
		render(w, r, d)
	})

	r.Methods("POST").Path("/plus/buy").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		pkg, ok := support.GoldPackageOf(r.FormValue("package"))
		if d.Village == nil || !ok {
			d.Error = "no such package"
			render(w, r, d)
			return
		}
		res, err := commandBus.Dispatch(r.Context(), buy_gold.Command{
			WorldID:       d.Village.WorldID,
			PlayerID:      d.Village.PlayerID,
			Amount:        pkg.Gold,
			TransactionID: uuid.New().String(),
			Package:       pkg.Name,
			CurrentTick:   d.Village.CurrentTick,
		})
		if err != nil {
			d.Error = rootCause(err).Error()
			render(w, r, d)
			return
		}
		settle(w, r, d, res, "?id=statement")
	})

	r.Methods("POST").Path("/plus/activate").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Tab = tabGold
		if d.Village == nil {
			render(w, r, d)
			return
		}
		res, err := commandBus.Dispatch(r.Context(), activate_plus.Command{
			WorldID:     d.Village.WorldID,
			PlayerID:    d.Village.PlayerID,
			Feature:     support.PlusFeature(r.FormValue("feature")),
			Gold:        d.Gold.Gold,
			CurrentTick: d.Village.CurrentTick,
		})
		if err != nil {
			d.Error = rootCause(err).Error()
			render(w, r, d)
			return
		}
		settle(w, r, d, res, "?id=3")
	})

	r.Methods("POST").Path("/plus/finish").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Tab = tabGold
		if d.Village == nil {
			render(w, r, d)
			return
		}
		res, err := commandBus.Dispatch(r.Context(), finish_construction.Command{
			WorldID:     d.Village.WorldID,
			VillageID:   d.Village.VillageID,
			PlayerID:    d.Village.PlayerID,
			Gold:        d.Gold.Gold,
			CurrentTick: d.Village.CurrentTick,
		})
		if err != nil {
			d.Error = rootCause(err).Error()
			render(w, r, d)
			return
		}
		// The build queue's link sends the player back to the village page.
		switch back := r.FormValue("back"); back {
		case "dorf1", "dorf2":
			if err := infra.WaitForProjectionAt(r.Context(), village_overview.ProjectionName, res.GlobalPosition); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, "/"+d.WorldID+"/"+back, http.StatusFound)
		default:
			settle(w, r, d, res, "?id=3")
		}
	})

	r.Methods("POST").Path("/plus/npc").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d.Tab = tabNPC
		if d.Village == nil {
			render(w, r, d)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var wanted support.Resources
		values := r.PostForm["m2[]"]
		for i := range wanted {
			if i < len(values) {
				wanted[i], _ = strconv.ParseInt(values[i], 10, 64)
			}
		}
		res, err := commandBus.Dispatch(r.Context(), npc_trade.Command{
			WorldID:         d.Village.WorldID,
			VillageID:       d.Village.VillageID,
			PlayerID:        d.Village.PlayerID,
			Resources:       wanted,
			Gold:            d.Gold.Gold,
			CurrentTick:     d.Village.CurrentTick,
			ProductionBonus: d.Village.Bonus,
		})
		if err != nil {
			d.Error = rootCause(err).Error()
			render(w, r, d)
			return
		}
		settle(w, r, d, res, "?id=npc&c")
	})
	return r
}

func rootCause(err error) error {
	for {
		inner := errors.Unwrap(err)
		if inner == nil {
			return err
		}
		err = inner
	}
}
