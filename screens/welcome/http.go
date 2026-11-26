package welcome

import (
	"context"
	"cqrs-travian/engine/slices/create_user_account"
	"cqrs-travian/engine/slices/trusted_login"
	"cqrs-travian/engine/support"
	"cqrs-travian/screens/discord_auth"
	"cqrs-travian/world"
	"embed"
	"encoding/base64"
	"encoding/json"
	"html/template"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

//go:embed template.html
var templateFS embed.FS

var tmpl = template.Must(template.ParseFS(templateFS, "template.html"))

type data struct {
	Username string
	WorldID  string
	Error    string
}

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, commandBus *cqrs.CommandBus) http.Handler {
	// GET /welcome/{worldId} — show tribe/region selection
	r.Methods("GET").Path("/welcome/{worldId}").Handler(
		kithttp.NewServer(
			func(ctx context.Context, request interface{}) (interface{}, error) {
				return request, nil
			},
			func(ctx context.Context, r *http.Request) (interface{}, error) {
				session, err := readPendingSession(r)
				if err != nil {
					return data{Error: "Session expired. Please sign up again."}, nil
				}
				return data{
					Username: session.Username,
					WorldID:  session.WorldID,
				}, nil
			},
			func(ctx context.Context, w http.ResponseWriter, i interface{}) error {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				if err := tmpl.Execute(w, i); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
				}
				return nil
			},
			options...,
		),
	)

	// POST /welcome/{worldId} — create account with chosen tribe/region
	r.Methods("POST").Path("/welcome/{worldId}").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := readPendingSession(r)
		if err != nil {
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}

		tribe := support.Tribe(r.FormValue("tribe"))
		quadrant := world.Quadrant(r.FormValue("quadrant"))
		if quadrant == "" {
			quadrant = world.QuadrantRandom
		}

		worldID, err := uuid.Parse(session.WorldID)
		if err != nil {
			http.Error(w, "invalid world", http.StatusBadRequest)
			return
		}

		password := session.Password
		if password == "" {
			password = uuid.New().String() // Discord users authenticate via Discord, not password
		}

		_, err = commandBus.Dispatch(context.Background(), create_user_account.Command{
			WorldID:    worldID,
			Username:   session.Username,
			Email:      session.Email,
			Password:   password,
			Tribe:      tribe,
			Quadrant:   quadrant,
			AutoVerify: true,
		})
		if err != nil {
			d := data{Username: session.Username, WorldID: session.WorldID, Error: err.Error()}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_ = tmpl.Execute(w, d)
			return
		}

		// Establish the new account's first session. The account was just
		// created (and auto-verified) by this same request, so no password
		// re-check is needed — TrustedCommand mirrors how Discord login
		// trusts an already-verified identity.
		sessionID := uuid.New()
		_, _ = commandBus.Dispatch(context.Background(), trusted_login.TrustedCommand{
			WorldID:   worldID,
			Username:  session.Username,
			SessionID: sessionID,
		})

		// Clear pending session, set player cookie
		http.SetCookie(w, &http.Cookie{Name: "discord_pending", Value: "", Path: "/", MaxAge: -1})
		//http.SetCookie(w, &http.Cookie{
		//	Name:     gamesession.CookieName(session.WorldID),
		//	Value:    sessionID.String(),
		//	Path:     "/",
		//	HttpOnly: true,
		//	SameSite: http.SameSiteLaxMode,
		//})
		http.Redirect(w, r, "/"+session.WorldID+"/dorf1?registered=1", http.StatusFound)
	})

	return r
}

func readPendingSession(r *http.Request) (*discord_auth.PendingSession, error) {
	cookie, err := r.Cookie("discord_pending")
	if err != nil {
		return nil, err
	}
	b, err := base64.URLEncoding.DecodeString(cookie.Value)
	if err != nil {
		return nil, err
	}
	var s discord_auth.PendingSession
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}
