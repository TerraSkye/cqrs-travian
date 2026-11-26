package login

import (
	"context"
	"cqrs-travian/engine/slices/active_session"
	trusted_login "cqrs-travian/engine/slices/authenticate_user"
	"cqrs-travian/infra"
	"embed"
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
	WorldID string
	Error   string
}

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, commandBus *cqrs.CommandBus) http.Handler {
	// GET /login/{worldId} — show login form
	r.Methods("GET").Path("/login/{worldId}").Handler(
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

	// POST /login/{worldId} — verify credentials, set session cookie
	r.Methods("POST").Path("/login/{worldId}").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		worldId, err := uuid.Parse(mux.Vars(r)["worldId"])
		if err != nil {
			return
		}

		username := r.FormValue("username")
		password := r.FormValue("password")

		render := func(errMsg string) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_ = tmpl.Execute(w, data{WorldID: worldId.String(), Error: errMsg})
		}

		if username == "" || password == "" {
			render("Username and password are required.")
			return
		}

		sessionID := uuid.New()
		res, err := commandBus.Dispatch(context.Background(), trusted_login.Command{
			WorldID:   worldId,
			Username:  username,
			Password:  password,
			SessionID: sessionID,
		})
		if err != nil {
			render(err.Error())
			return
		}

		// The village page reads the session from a projection; wait for
		// it to have the login before sending the player there.
		if err := infra.WaitForProjectionAt(r.Context(), active_session.ProjectionName, res.GlobalPosition); err != nil {
			render(err.Error())
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     infra.CookieName(worldId.String()),
			Value:    sessionID.String(),
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
		http.Redirect(w, r, "/"+worldId.String()+"/dorf1", http.StatusFound)
	})

	return r
}
