package infra

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type ctxKey string

// Define constants for context keys
const (
	sessionID ctxKey = "sessionID"
)

// CookieName returns the per-world session cookie name. Scoped per world
// (rather than a single shared "player" cookie) so a player logged into
// multiple worlds at once — each in its own tab — keeps a separate session
// per world instead of the most recent login clobbering the others.
func CookieName(worldId string) string {
	return "player_" + worldId
}

func Session(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		worldId := mux.Vars(r)["worldId"]

		cookie, err := r.Cookie(CookieName(worldId))
		if err != nil {
			http.Redirect(w, r, "/login/"+worldId, http.StatusFound)
			return
		}
		id, err := uuid.Parse(cookie.Value)
		if err != nil {
			http.Redirect(w, r, "/login"+worldId, http.StatusFound)
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionID, id)))
	})

}

func GetSessionFromContext(ctx context.Context) uuid.UUID {
	if v := ctx.Value(sessionID); v != nil {
		if id, ok := v.(uuid.UUID); ok {
			return id
		}
	}
	return uuid.Nil
}
