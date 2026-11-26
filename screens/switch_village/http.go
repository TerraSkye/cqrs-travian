// Package switch_village changes the session's active village to another
// of the player's villages, from the village list on the village pages.
package switch_village

import (
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/session"
	"cqrs-travian/infra"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus, commandBus *cqrs.CommandBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)

	r.Methods("POST").Path("/switch-village").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		worldID := mux.Vars(r)["worldId"]
		sessionID := infra.GetSessionFromContext(r.Context())
		s, err := getSession(r.Context(), active_session.GetSessionQuery{SessionID: sessionID})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		villageID, err := uuid.Parse(r.FormValue("village_id"))
		if err != nil || !s.Found {
			http.Redirect(w, r, "/"+worldID+"/dorf1", http.StatusFound)
			return
		}
		res, err := commandBus.Dispatch(r.Context(), session.SwitchActiveVillageCommand{
			WorldID:   s.WorldID,
			Username:  s.Username,
			SessionID: sessionID,
			VillageID: villageID,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		if err := infra.WaitForProjectionAt(r.Context(), active_session.ProjectionName, res.GlobalPosition); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/"+worldID+"/dorf1", http.StatusFound)
	})
	return r
}
