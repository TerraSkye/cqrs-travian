// Package statistiken is the statistics page (statistiken.php): the
// player rankings by population, per tribe, by attack and defence points,
// the top 10 boxes, the village ranking and the world's figures, with the
// alliance, hero and Wonder of the World tabs drawn empty until those
// systems exist.
package statistiken

import (
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/statistics"
	statsui "cqrs-travian/engine/slices/statistics/ui"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/slices/world_map"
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

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
	getWorld := cqrs.NewQueryGateway[world_map.Query, *world_map.ReadModel](queryBus)
	getPage := cqrs.NewQueryGateway[statistics.PageQuery, *statistics.PageReadModel](queryBus)
	getTop10 := cqrs.NewQueryGateway[statistics.Top10Query, *statistics.Top10ReadModel](queryBus)
	getVillages := cqrs.NewQueryGateway[statistics.VillagePageQuery, *statistics.VillagePageReadModel](queryBus)
	getGeneral := cqrs.NewQueryGateway[statistics.GeneralQuery, *statistics.GeneralReadModel](queryBus)
	getAlliances := cqrs.NewQueryGateway[alliances.ListQuery, *alliances.ListReadModel](queryBus)

	// GET /{worldId}/statistiken?id=<tab>&rank=<n>&name=<player>&page=<n>
	// (statistiken.php:20-24, 115-166). id picks the tab as the legacy
	// numbered them; rank or name picks the page and the highlighted row;
	// page=<n> is an addition for the n-th page of 20. idd is accepted and
	// ignored: this TravianZ version has no sub-tab parameter.
	r.Methods("GET").Path("/statistiken").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		worldID, err := uuid.Parse(mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		session, err := getSession(r.Context(), active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(r.Context())})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		q := r.URL.Query()
		d := pageData{WorldID: worldID.String(), Username: session.Username, Tab: tab(q.Get("id"))}
		village, err := getVillage(r.Context(), village_overview.Query{VillageID: session.ActiveVillageID})
		switch {
		case err == nil:
			d.Village = village.Data
		case !errors.Is(err, village_overview.ErrVillageNotFound):
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var viewer, viewerVillage uuid.UUID
		if d.Village != nil {
			viewer, viewerVillage = d.Village.PlayerID, d.Village.VillageID
		}
		rank, _ := strconv.Atoi(q.Get("rank"))
		if page, _ := strconv.Atoi(q.Get("page")); rank == 0 && page > 1 {
			rank = (page-1)*statistics.PageSize + 1
		}
		name := q.Get("name")

		switch d.Tab {
		case statsui.TabPlayers, statsui.TabRomans, statsui.TabTeutons, statsui.TabGauls, statsui.TabAttackers, statsui.TabDefenders:
			query := statistics.PageQuery{WorldID: worldID, ViewerID: viewer, Rank: rank, Name: name}
			switch d.Tab {
			case statsui.TabRomans:
				query.Tribe = support.Roman
			case statsui.TabTeutons:
				query.Tribe = support.Teutons
			case statsui.TabGauls:
				query.Tribe = support.Gual
			case statsui.TabAttackers:
				query.Ranking = statistics.ByAttack
			case statsui.TabDefenders:
				query.Ranking = statistics.ByDefence
			}
			if d.Page, err = getPage(r.Context(), query); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		case statsui.TabTop10:
			if d.Top10, err = getTop10(r.Context(), statistics.Top10Query{WorldID: worldID, ViewerID: viewer}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		case statsui.TabVillages:
			if d.Villages, err = getVillages(r.Context(), statistics.VillagePageQuery{WorldID: worldID, VillageID: viewerVillage, Rank: rank, Name: name}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			wm, err := getWorld(r.Context(), world_map.Query{WorldId: worldID})
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			d.TileID = wm.Data.Id
		case statsui.TabAlliances, statsui.TabAllyAtt, statsui.TabAllyDef, statsui.TabAllyTop10:
			list, err := getAlliances(r.Context(), alliances.ListQuery{WorldID: worldID})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			d.Alliances = list.Data
		case statsui.TabGeneral:
			if d.General, err = getGeneral(r.Context(), statistics.GeneralQuery{WorldID: worldID}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page(d).Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	return r
}

// tab maps ?id= to a known tab; anything else is the player overview, as
// statistiken.php:164-166 fell back to overview.tpl.
func tab(id string) string {
	switch id {
	case statsui.TabRomans, statsui.TabTeutons, statsui.TabGauls, statsui.TabAttackers, statsui.TabDefenders, statsui.TabTop10,
		statsui.TabVillages, statsui.TabAlliances, statsui.TabAllyAtt, statsui.TabAllyDef, statsui.TabAllyTop10,
		statsui.TabHeroes, statsui.TabGeneral, statsui.TabWW:
		return id
	}
	return statsui.TabPlayers
}
