// Package reports is the reports page (berichte): a player's battle
// reports, and one report in full.
package reports

import (
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/infra"
	"errors"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
	getReports := cqrs.NewQueryGateway[battle_reports.Query, *battle_reports.ReadModel](queryBus)

	r.Methods("GET").Path("/berichte").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := getSession(r.Context(), active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(r.Context())})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		d := pageData{WorldID: mux.Vars(r)["worldId"], Username: session.Username}
		village, err := getVillage(r.Context(), village_overview.Query{VillageID: session.ActiveVillageID})
		switch {
		case err == nil:
			d.Village = village.Data
		case !errors.Is(err, village_overview.ErrVillageNotFound):
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if d.Village != nil {
			reportID, _ := uuid.Parse(r.URL.Query().Get("id"))
			list, err := getReports(r.Context(), battle_reports.Query{PlayerID: d.Village.PlayerID, ReportID: reportID})
			if err == nil {
				if reportID != uuid.Nil && len(list.Data) == 1 {
					d.Detail = &list.Data[0]
				} else {
					d.Reports = list.Data
				}
			}
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page(d).Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	return r
}
