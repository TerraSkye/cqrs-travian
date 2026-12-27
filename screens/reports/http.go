// Package reports is the reports page (berichte): a player's battle
// reports, and one report in full.
package reports

import (
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/archive_report"
	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/slices/delete_report"
	"cqrs-travian/engine/slices/plus_features"
	"cqrs-travian/engine/slices/read_report"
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

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus, commandBus *cqrs.CommandBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
	getReports := cqrs.NewQueryGateway[battle_reports.Query, *battle_reports.ReadModel](queryBus)
	getPlus := cqrs.NewQueryGateway[plus_features.Query, *plus_features.ReadModel](queryBus)

	r.Methods("GET").Path("/berichte").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := getSession(r.Context(), active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(r.Context())})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		q := r.URL.Query()
		d := pageData{WorldID: mux.Vars(r)["worldId"], Username: session.Username, Tab: q.Get("t"), Asc: q.Get("o") == "1"}
		d.Offset, _ = strconv.Atoi(q.Get("s"))
		if _, ok := categories[d.Tab]; !ok && d.Tab != "5" {
			d.Tab = ""
		}
		village, err := getVillage(r.Context(), village_overview.Query{VillageID: session.ActiveVillageID})
		switch {
		case err == nil:
			d.Village = village.Data
		case !errors.Is(err, village_overview.ErrVillageNotFound):
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if d.Village != nil {
			plus, err := getPlus(r.Context(), plus_features.Query{PlayerID: d.Village.PlayerID})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			d.Plus = plus.Data.Active(support.PlusAccount)
		}
		if d.Tab == "5" && !d.Plus {
			d.Tab = ""
		}
		if d.Village != nil {
			reportID, _ := uuid.Parse(r.URL.Query().Get("id"))
			list, err := getReports(r.Context(), battle_reports.Query{PlayerID: d.Village.PlayerID, ReportID: reportID})
			if err == nil {
				if reportID != uuid.Nil && len(list.Data) == 1 {
					d.Detail = &list.Data[0]
					// Opening a report of the player's list marks it read
					// (Message::getReadNotice); the list query vouches it
					// is theirs (read_report rule 2).
					if !d.Detail.Read {
						res, err := commandBus.Dispatch(r.Context(), read_report.Command{WorldID: d.Detail.WorldID, ReportID: reportID, PlayerID: d.Village.PlayerID, CurrentTick: d.Village.CurrentTick})
						if err == nil {
							err = infra.WaitForProjectionAt(r.Context(), battle_reports.ProjectionName, res.GlobalPosition)
						}
						if err != nil {
							http.Error(w, err.Error(), http.StatusInternalServerError)
							return
						}
						d.Detail.Read = true
					}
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
	// The list's delete, archive and back: the reports ticked (n1..n10,
	// Message::removeNotice, archiveNotice, unarchiveNotice) that are in
	// the player's list, then back to the list as it was.
	r.Methods("POST").Path("/berichte").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := getSession(r.Context(), active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(r.Context())})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		village, err := getVillage(r.Context(), village_overview.Query{VillageID: session.ActiveVillageID})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		list, err := getReports(r.Context(), battle_reports.Query{PlayerID: village.Data.PlayerID})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		ticked := map[uuid.UUID]bool{}
		for i := 1; i <= perPage; i++ {
			if id, err := uuid.Parse(r.PostForm.Get("n" + strconv.Itoa(i))); err == nil {
				ticked[id] = true
			}
		}
		// An image button posts its click as name.x and name.y.
		pressed := func(name string) bool { return r.PostForm.Has(name+".x") || r.PostForm.Has(name) }
		archive, back := pressed("archive"), pressed("start")
		plus := false
		if archive {
			p, err := getPlus(r.Context(), plus_features.Query{PlayerID: village.Data.PlayerID})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			plus = p.Data.Active(support.PlusAccount)
		}
		var last uint64
		for _, rep := range list.Data {
			if !ticked[rep.ReportID] {
				continue
			}
			var cmd cqrs.Command = delete_report.Command{WorldID: rep.WorldID, ReportID: rep.ReportID, PlayerID: village.Data.PlayerID}
			if archive || back {
				cmd = archive_report.Command{WorldID: rep.WorldID, ReportID: rep.ReportID, PlayerID: village.Data.PlayerID, Archive: archive, Plus: plus}
			}
			res, err := commandBus.Dispatch(r.Context(), cmd)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			last = max(last, res.GlobalPosition)
		}
		if err := infra.WaitForProjectionAt(r.Context(), battle_reports.ProjectionName, last); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, r.URL.RequestURI(), http.StatusFound)
	})
	return r
}
