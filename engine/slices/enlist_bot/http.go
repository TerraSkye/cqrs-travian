package enlist_bot

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"cqrs-travian/engine/bots"
	"cqrs-travian/engine/slices/create_user_account"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

// MakeHttpHandler serves POST /debug/travian/bots: {"world_id", "count",
// "profile"} adds count bot players to the world, each an ordinary
// verified account (BotN, a random password nobody knows, the tribes and
// quadrants in turn) enlisted with the profile. It answers the usernames.
func MakeHttpHandler(r *mux.Router, commandBus *cqrs.CommandBus) http.Handler {
	r.Methods("POST").Path("/debug/travian/bots").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			WorldID string       `json:"world_id"`
			Count   int          `json:"count"`
			Profile bots.Profile `json:"profile"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		worldID, err := uuid.Parse(req.WorldID)
		if err != nil || req.Count < 1 || req.Count > 100 {
			http.Error(w, "world_id and a count of 1-100 are needed", http.StatusBadRequest)
			return
		}
		if req.Profile == "" {
			req.Profile = bots.ProfileBuilder
		}
		if !bots.Known(req.Profile) {
			http.Error(w, ErrUnknownProfile.Error(), http.StatusBadRequest)
			return
		}
		tribes := []support.Tribe{support.Roman, support.Teutons, support.Gual}
		quadrants := []world.Quadrant{world.QuadrantNW, world.QuadrantNE, world.QuadrantSW, world.QuadrantSE}
		var added []string
		for n := 1; len(added) < req.Count && n <= 10000; n++ {
			name := "Bot" + strconv.Itoa(n)
			_, err := commandBus.Dispatch(r.Context(), create_user_account.Command{
				WorldID: worldID, Username: name, Email: name + "@bots.invalid", Password: secret(),
				Tribe: tribes[len(added)%len(tribes)], Quadrant: quadrants[len(added)%len(quadrants)], AutoVerify: true,
			})
			if errors.Is(err, create_user_account.ErrUsernameAlreadyExists) || errors.Is(err, create_user_account.ErrEmailAlreadyExists) {
				continue
			}
			if err != nil {
				http.Error(w, err.Error(), http.StatusUnprocessableEntity)
				return
			}
			if _, err := commandBus.Dispatch(r.Context(), Command{WorldID: worldID, Username: name, Profile: req.Profile}); err != nil {
				http.Error(w, err.Error(), http.StatusUnprocessableEntity)
				return
			}
			added = append(added, name)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"bots": added})
	})
	return r
}

// secret is a password nobody is told: bots do not log in.
func secret() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
