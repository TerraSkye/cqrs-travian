package signup

import (
	"context"
	"cqrs-travian/screens/discord_auth"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

//go:embed template.html
var templateFS embed.FS

var tmpl = template.Must(template.ParseFS(templateFS, "template.html"))

type data struct {
	WorldID string
	Error   string
}

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, _ *cqrs.CommandBus) http.Handler {
	// GET — show signup form (credentials only)
	r.Methods("GET").Path("/register/{worldId}").Handler(
		kithttp.NewServer(
			func(ctx context.Context, request interface{}) (interface{}, error) {
				return request, nil
			},
			func(ctx context.Context, r *http.Request) (interface{}, error) {
				return data{WorldID: mux.Vars(r)["worldId"]}, nil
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

	// POST — validate credentials, store pending session, redirect to tribe+region step
	r.Methods("POST").Path("/register/{worldId}").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		worldId := mux.Vars(r)["worldId"]
		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")

		if username == "" || email == "" || password == "" {
			d := data{WorldID: worldId, Error: "Username, email and password are required."}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_ = tmpl.Execute(w, d)
			return
		}

		session := discord_auth.PendingSession{
			WorldID:  worldId,
			Username: username,
			Email:    email,
			Password: password,
		}
		sessionBytes, _ := json.Marshal(session)
		http.SetCookie(w, &http.Cookie{
			Name:     "discord_pending",
			Value:    base64.URLEncoding.EncodeToString(sessionBytes),
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   600,
		})
		http.Redirect(w, r, fmt.Sprintf("/welcome/%s", worldId), http.StatusFound)
	})

	return r
}
