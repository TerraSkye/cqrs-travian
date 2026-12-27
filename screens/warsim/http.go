// Package warsim is the combat simulator (warsim.php, Templates/Simulator):
// the tribes to compare, the attacker's and defenders' troops with their
// smithy levels, walls, Palace, Stonemason's Lodge and populations, and
// the battle's outcome from the same calculation the game fights with
// (support.Battle). Nothing is sent: it only reads the player's tribe.
package warsim

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/infra"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

// MakeHttpHandler serves GET /warsim (the tribe choice; target=4 with
// u31..u40 prefills Nature, as the oasis page's link did) and POST
// /warsim (the forms for the tribes chosen and, with troops, the result).
func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)

	load := func(ctx context.Context, worldID string) (pageData, error) {
		session, err := getSession(ctx, active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(ctx)})
		if err != nil {
			return pageData{}, err
		}
		d := pageData{WorldID: worldID, Username: session.Username, Tribe: 1, Values: url.Values{}}
		village, err := getVillage(ctx, village_overview.Query{VillageID: session.ActiveVillageID})
		switch {
		case err == nil:
			d.Village = village.Data
			d.Tribe = tribeNumber(d.Village.Tribe)
		case !errors.Is(err, village_overview.ErrVillageNotFound):
			return d, err
		}
		return d, nil
	}

	render := func(w http.ResponseWriter, r *http.Request, d pageData) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page(d).Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}

	r.Methods("GET").Path("/warsim").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		q := r.URL.Query()
		if q.Get("target") != "" {
			// Only Nature comes by link (warsim.php:103-113): the
			// animals of an oasis as u31..u40.
			d.Targets = []int{nature}
			for i := 31; i <= 40; i++ {
				if n := q.Get("u" + strconv.Itoa(i)); n != "" {
					d.Values.Set("a2_"+strconv.Itoa(i), strconv.FormatInt(count(q, "u"+strconv.Itoa(i), 0), 10))
				}
			}
		}
		render(w, r, d)
	})

	r.Methods("POST").Path("/warsim").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// Battle::procSim: an attacker tribe and at least one defender.
		if tribe, err := strconv.Atoi(r.PostForm.Get("a1_v")); err == nil && tribe >= 1 && tribe <= 3 {
			for i := 1; i <= nature; i++ {
				if r.PostForm.Has("a2_v" + strconv.Itoa(i)) {
					d.Targets = append(d.Targets, i)
				}
			}
			if len(d.Targets) > 0 {
				d.Tribe = tribe
			}
		}
		d.Raid = r.PostForm.Get("ktyp") == "1"
		d.Values = r.PostForm
		if len(d.Targets) > 0 {
			d.Result = simulate(d)
		}
		render(w, r, d)
	})
	return r
}
