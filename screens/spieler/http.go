// Package spieler is the player profile (spieler.php?uid=): a player's
// rank, tribe, alliance and villages, with a "Write message" link for
// another player. The profile editing tabs (s=1..3) are not ported: the
// own profile shows them greyed, as the legacy did for a sitter.
package spieler

import (
	"errors"
	"net/http"

	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/player_villages"
	"cqrs-travian/engine/slices/statistics"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/infra"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
	getPlayer := cqrs.NewQueryGateway[statistics.PlayerQuery, *statistics.PlayerReadModel](queryBus)
	getVillages := cqrs.NewQueryGateway[player_villages.Query, *player_villages.ReadModel](queryBus)
	getAlliance := cqrs.NewQueryGateway[alliances.Query, *alliances.ReadModel](queryBus)
	getWorld := cqrs.NewQueryGateway[world_map.Query, *world_map.ReadModel](queryBus)

	// GET /{worldId}/spieler?uid=<player>; without uid, the viewer's own.
	r.Methods("GET").Path("/spieler").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
		d := pageData{WorldID: worldID.String(), Username: session.Username}
		active, err := getVillage(r.Context(), village_overview.Query{VillageID: session.ActiveVillageID})
		switch {
		case err == nil:
			d.Village = active.Data
		case !errors.Is(err, village_overview.ErrVillageNotFound):
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		playerID, err := uuid.Parse(r.URL.Query().Get("uid"))
		if err != nil && d.Village != nil {
			playerID = d.Village.PlayerID
		}
		player, err := getPlayer(r.Context(), statistics.PlayerQuery{WorldID: worldID, PlayerID: playerID})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !player.Found {
			http.NotFound(w, r)
			return
		}
		d.Player = player.Data
		d.Own = d.Village != nil && d.Village.PlayerID == playerID
		if d.Player.AllianceID != uuid.Nil {
			if a, err := getAlliance(r.Context(), alliances.Query{AllianceID: d.Player.AllianceID}); err == nil && a.Data != nil {
				d.AllianceName = a.Data.Name
			}
		}
		owned, err := getVillages(r.Context(), player_villages.Query{PlayerID: playerID})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		capital := map[uuid.UUID]bool{}
		for _, v := range owned.Data {
			capital[v.VillageID] = v.IsCapital
		}
		world, err := getWorld(r.Context(), world_map.Query{WorldId: worldID})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		for _, v := range player.Villages {
			c, _ := world.Data.GetCoordinate(v.Coordinate.X(), v.Coordinate.Y())
			d.Villages = append(d.Villages, village{Name: v.Name, TileID: world.Data.Id(c), X: v.Coordinate.X(), Y: v.Coordinate.Y(), Population: v.Population, IsCapital: capital[v.VillageID]})
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page(d).Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	return r
}
