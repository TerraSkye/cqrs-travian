// Package spieler is the player profile (spieler.php): a player's rank,
// tribe, alliance, profile and villages, with a "Write message" link for
// another player (?uid=); for the own player the "Change profile" form
// (?s=1) saves the profile (change_profile) and the village names
// (rename_village); the Preferences tab (?s=2) edits the direct links
// (save_direct_links). Account (s=3) is not ported.
package spieler

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/change_profile"
	"cqrs-travian/engine/slices/direct_links"
	"cqrs-travian/engine/slices/player_medals"
	"cqrs-travian/engine/slices/player_profiles"
	"cqrs-travian/engine/slices/player_villages"
	"cqrs-travian/engine/slices/plus_features"
	"cqrs-travian/engine/slices/rename_village"
	"cqrs-travian/engine/slices/save_direct_links"
	"cqrs-travian/engine/slices/statistics"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus, commandBus *cqrs.CommandBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
	getPlayer := cqrs.NewQueryGateway[statistics.PlayerQuery, *statistics.PlayerReadModel](queryBus)
	getVillages := cqrs.NewQueryGateway[player_villages.Query, *player_villages.ReadModel](queryBus)
	getAlliance := cqrs.NewQueryGateway[alliances.Query, *alliances.ReadModel](queryBus)
	getWorld := cqrs.NewQueryGateway[world_map.Query, *world_map.ReadModel](queryBus)
	getProfile := cqrs.NewQueryGateway[player_profiles.Query, *player_profiles.ReadModel](queryBus)
	getLinks := cqrs.NewQueryGateway[direct_links.Query, *direct_links.ReadModel](queryBus)
	getPlus := cqrs.NewQueryGateway[plus_features.Query, *plus_features.ReadModel](queryBus)
	getMedals := cqrs.NewQueryGateway[player_medals.Query, *player_medals.ReadModel](queryBus)

	// prefs fills the Preferences tab: the own links and whether the
	// Plus account runs.
	prefs := func(ctx context.Context, d *pageData) error {
		links, err := getLinks(ctx, direct_links.Query{PlayerID: d.Player.PlayerID})
		if err != nil {
			return err
		}
		plus, err := getPlus(ctx, plus_features.Query{PlayerID: d.Player.PlayerID})
		if err != nil {
			return err
		}
		d.Prefs, d.Links, d.Plus = true, links.Data, plus.Data.Active(support.PlusAccount)
		return nil
	}

	// saveLinks saves the links and waits for the read model.
	saveLinks := func(ctx context.Context, d pageData, links []events.DirectLink) error {
		res, err := commandBus.Dispatch(ctx, save_direct_links.Command{
			WorldID: d.Village.WorldID, PlayerID: d.Player.PlayerID,
			Links: links, CurrentTick: d.Village.CurrentTick,
		})
		if err != nil {
			return err
		}
		return infra.WaitForProjectionAt(ctx, direct_links.ProjectionName, res.GlobalPosition)
	}

	// load reads the viewer and the player shown: playerID, or the
	// viewer's own when uuid.Nil. found is false for an unknown player.
	load := func(ctx context.Context, worldID uuid.UUID, playerID uuid.UUID) (d pageData, found bool, err error) {
		session, err := getSession(ctx, active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(ctx)})
		if err != nil {
			return d, false, err
		}
		d = pageData{WorldID: worldID.String(), Username: session.Username, Now: time.Now()}
		active, err := getVillage(ctx, village_overview.Query{VillageID: session.ActiveVillageID})
		switch {
		case err == nil:
			d.Village = active.Data
		case !errors.Is(err, village_overview.ErrVillageNotFound):
			return d, false, err
		}
		if playerID == uuid.Nil && d.Village != nil {
			playerID = d.Village.PlayerID
		}
		player, err := getPlayer(ctx, statistics.PlayerQuery{WorldID: worldID, PlayerID: playerID})
		if err != nil || !player.Found {
			return d, false, err
		}
		d.Player = player.Data
		d.Own = d.Village != nil && d.Village.PlayerID == playerID
		if d.Player.AllianceID != uuid.Nil {
			if a, err := getAlliance(ctx, alliances.Query{AllianceID: d.Player.AllianceID}); err == nil && a.Data != nil {
				d.AllianceName = a.Data.Name
			}
		}
		profile, err := getProfile(ctx, player_profiles.Query{PlayerID: playerID})
		if err != nil {
			return d, false, err
		}
		d.Profile = profile.Data
		medals, err := getMedals(ctx, player_medals.Query{PlayerID: playerID})
		if err != nil {
			return d, false, err
		}
		d.Medals = medals.Data
		owned, err := getVillages(ctx, player_villages.Query{PlayerID: playerID})
		if err != nil {
			return d, false, err
		}
		capital := map[uuid.UUID]bool{}
		for _, v := range owned.Data {
			capital[v.VillageID] = v.IsCapital
		}
		world, err := getWorld(ctx, world_map.Query{WorldId: worldID})
		if err != nil {
			return d, false, err
		}
		for _, v := range player.Villages {
			c, _ := world.Data.GetCoordinate(v.Coordinate.X(), v.Coordinate.Y())
			d.Villages = append(d.Villages, village{VillageID: v.VillageID, Name: v.Name, TileID: world.Data.Id(c), X: v.Coordinate.X(), Y: v.Coordinate.Y(), Population: v.Population, IsCapital: capital[v.VillageID]})
		}
		return d, true, nil
	}

	render := func(w http.ResponseWriter, r *http.Request, d pageData) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page(d).Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}

	// GET /{worldId}/spieler?uid=<player>; without uid the viewer's own;
	// ?s=1 the own profile's form, ?s=2 the preferences (&del=<n> deletes
	// the n-th direct link, as preference.tpl's ?del= did); another s
	// goes to the overview, as spieler.php:155-158 sent it.
	r.Methods("GET").Path("/spieler").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		worldID, err := uuid.Parse(mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		q := r.URL.Query()
		playerID, _ := uuid.Parse(q.Get("uid"))
		d, found, err := load(r.Context(), worldID, playerID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !found {
			http.NotFound(w, r)
			return
		}
		if q.Has("s") && !q.Has("uid") {
			switch {
			case !d.Own:
			case q.Get("s") == "1":
				d.Edit = true
				render(w, r, d)
				return
			case q.Get("s") == "2":
				if err := prefs(r.Context(), &d); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				if i, err := strconv.Atoi(q.Get("del")); err == nil && i >= 0 && i < len(d.Links) {
					if err := saveLinks(r.Context(), d, slices.Delete(slices.Clone(d.Links), i, i+1)); err != nil {
						http.Error(w, err.Error(), http.StatusInternalServerError)
						return
					}
					http.Redirect(w, r, "/"+d.WorldID+"/spieler?s=2", http.StatusFound)
					return
				}
				render(w, r, d)
				return
			}
			http.Redirect(w, r, "/"+d.WorldID+"/spieler?uid="+d.Player.PlayerID.String(), http.StatusFound)
			return
		}
		render(w, r, d)
	})

	// POST /{worldId}/spieler (ft=p1): Profile::updateProfile, then the
	// overview.
	r.Methods("POST").Path("/spieler").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		worldID, err := uuid.Parse(mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		d, found, err := load(r.Context(), worldID, uuid.Nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !found || !d.Own {
			http.NotFound(w, r)
			return
		}
		atoi := func(name string) int { n, _ := strconv.Atoi(r.FormValue(name)); return n }
		if r.FormValue("ft") == "p2" {
			// preference.tpl: the rows nr<i>/linkname<i>/linkziel<i>; a
			// row without a number is skipped, as the legacy did.
			if err := prefs(r.Context(), &d); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			var links []events.DirectLink
			for i := 0; r.Form.Has("linkname" + strconv.Itoa(i)); i++ {
				n := strconv.Itoa(i)
				if strings.TrimSpace(r.FormValue("nr"+n)) == "" {
					continue
				}
				links = append(links, events.DirectLink{Pos: atoi("nr" + n), Name: r.FormValue("linkname" + n), URL: r.FormValue("linkziel" + n)})
			}
			if err := saveLinks(r.Context(), d, links); err != nil {
				d.Error = rootCause(err).Error()
				render(w, r, d)
				return
			}
			http.Redirect(w, r, "/"+d.WorldID+"/spieler?s=2", http.StatusFound)
			return
		}
		fail := func(err error) {
			d.Edit, d.Error = true, rootCause(err).Error()
			render(w, r, d)
		}
		res, err := commandBus.Dispatch(r.Context(), change_profile.Command{
			WorldID: worldID, PlayerID: d.Player.PlayerID,
			BirthYear: atoi("jahr"), BirthMonth: atoi("monat"), BirthDay: atoi("tag"),
			Gender: atoi("mw"), Location: r.FormValue("ort"),
			Description: r.FormValue("be1"), Note: r.FormValue("be2"),
			Now: d.Now,
		})
		if err != nil {
			fail(err)
			return
		}
		last := res.GlobalPosition
		for i, v := range d.Villages {
			name := r.FormValue("dname" + strconv.Itoa(i))
			res, err := commandBus.Dispatch(r.Context(), rename_village.Command{WorldID: worldID, VillageID: v.VillageID, PlayerID: d.Player.PlayerID, Name: name})
			if err != nil {
				fail(err)
				return
			}
			last = max(last, res.GlobalPosition)
		}
		for _, projection := range []string{player_profiles.ProjectionName, statistics.ProjectionName, village_overview.ProjectionName} {
			if err := infra.WaitForProjectionAt(r.Context(), projection, last); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		http.Redirect(w, r, "/"+d.WorldID+"/spieler?uid="+d.Player.PlayerID.String(), http.StatusFound)
	})
	return r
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
