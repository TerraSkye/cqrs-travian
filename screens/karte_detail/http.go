// Package karte_detail is the map's tile page (karte.php?d=): what stands
// on a tile, its land or bonus, and what the player can do there.
package karte_detail

import (
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/slices/culture_points"
	"cqrs-travian/engine/slices/oases"
	"cqrs-travian/engine/slices/player_alliance"
	"cqrs-travian/engine/slices/player_villages"
	"cqrs-travian/engine/slices/village_overview"
	villageui "cqrs-travian/engine/slices/village_overview/ui"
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

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, bus *cqrs.QueryBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](bus)
	getWorld := cqrs.NewQueryGateway[world_map.Query, *world_map.ReadModel](bus)
	getTile := cqrs.NewQueryGateway[world_map.TileQuery, *world_map.TileReadModel](bus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](bus)
	getCulture := cqrs.NewQueryGateway[culture_points.Query, *culture_points.ReadModel](bus)
	getVillages := cqrs.NewQueryGateway[player_villages.Query, *player_villages.ReadModel](bus)
	getMembership := cqrs.NewQueryGateway[player_alliance.Query, *player_alliance.ReadModel](bus)
	getAlliance := cqrs.NewQueryGateway[alliances.Query, *alliances.ReadModel](bus)
	getOasis := cqrs.NewQueryGateway[oases.Query, *oases.ReadModel](bus)
	getReports := cqrs.NewQueryGateway[battle_reports.Query, *battle_reports.ReadModel](bus)

	r.Methods("GET").Path("/karte").Queries("d", "{\\d+}", "c", "{[a-z]\\d}").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		worldID, err := uuid.Parse(mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		d := pageData{WorldID: worldID.String()}
		if session, err := getSession(r.Context(), active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(r.Context())}); err == nil {
			d.Username = session.Username
			if village, err := getVillage(r.Context(), village_overview.Query{VillageID: session.ActiveVillageID}); err == nil {
				d.Village = village.Data
				if cp, err := getCulture(r.Context(), culture_points.Query{PlayerID: village.Data.PlayerID}); err == nil {
					d.Culture.Total, d.Culture.PerDay = cp.Total, cp.PerDay
				}
				if list, err := getVillages(r.Context(), player_villages.Query{PlayerID: village.Data.PlayerID}); err == nil {
					d.Culture.Villages = len(list.Data)
				}
			} else if !errors.Is(err, village_overview.ErrVillageNotFound) {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		wm, err := getWorld(r.Context(), world_map.Query{WorldId: worldID})
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		tileID, _ := strconv.Atoi(r.URL.Query().Get("d"))
		coord, err := wm.Data.GetCoordinateById(tileID)
		if err == nil {
			if tile, err := getTile(r.Context(), world_map.TileQuery{WorldID: worldID, X: coord.X(), Y: coord.Y()}); err == nil {
				d.Tile = tile
				if tile.Occupied {
					if target, err := getVillage(r.Context(), village_overview.Query{VillageID: tile.VillageID}); err == nil {
						d.Target = target.Data
						// The owner's alliance (vilview.tpl linked allianz.php?aid=).
						if me, err := getMembership(r.Context(), player_alliance.Query{PlayerID: target.Data.PlayerID}); err == nil && me.Member {
							if a, err := getAlliance(r.Context(), alliances.Query{AllianceID: me.AllianceID}); err == nil {
								d.Alliance = a.Data
							}
						}
					}
				}
				if tile.Occupied && d.Village != nil {
					if list, err := getReports(r.Context(), battle_reports.Query{PlayerID: d.Village.PlayerID}); err == nil {
						d.Reports = reportsOn(list.Data, tile.VillageID, d.Target != nil && d.Target.PlayerID == d.Village.PlayerID)
					}
				}
				if tile.IsOasis {
					// The animals as the raids left them, grown back; an
					// oasis never raided holds its first roll.
					if o, err := getOasis(r.Context(), oases.Query{OasisID: tile.OasisID}); err == nil {
						d.Animals = o.Data.AnimalsNow()
					} else {
						d.Animals = support.InitialOasisAnimals(tile.Tile.LayoutID(), tile.Seed, tile.TileID)
					}
				}
				if d.Village != nil {
					d.Distance = world.Distance(d.Village.Coordinate, tile.Coordinate, tile.Size)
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

var _ = villageui.NewTimers
