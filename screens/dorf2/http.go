package dorf2

import (
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/gold_balance"
	"cqrs-travian/engine/slices/player_villages"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/infra"
	"errors"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

// MakeHttpHandler serves the village centre (dorf2): the active
// village's buildings and its build queue, from the
// village_overview read model. The page chrome is ported from the original
// client; the village itself is rendered by village_overview/ui.
func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
	getVillages := cqrs.NewQueryGateway[player_villages.Query, *player_villages.ReadModel](queryBus)
	getGold := cqrs.NewQueryGateway[gold_balance.Query, *gold_balance.ReadModel](queryBus)

	r.Methods("GET").Path("/dorf2").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := getSession(r.Context(), active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(r.Context())})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		d := pageData{WorldID: mux.Vars(r)["worldId"], Username: session.Username}
		if _, err := r.Cookie("t3l"); err == nil {
			d.ShowLevels = true
		}
		village, err := getVillage(r.Context(), village_overview.Query{VillageID: session.ActiveVillageID})
		switch {
		case err == nil:
			d.Village = village.Data
			if list, err := getVillages(r.Context(), player_villages.Query{PlayerID: village.Data.PlayerID}); err == nil {
				d.Villages = list.Data
			}
			if gold, err := getGold(r.Context(), gold_balance.Query{PlayerID: village.Data.PlayerID}); err == nil {
				d.Gold = gold.Data.Gold
			}
		case !errors.Is(err, village_overview.ErrVillageNotFound):
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page(d).Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	return r
}
