package guide

import (
	"context"
	"embed"
	"html/template"
	"net/http"
	"strconv"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
)

//go:embed template.html
var templateFS embed.FS

var tmpl = template.Must(template.ParseFS(templateFS, "template.html"))

type data struct {
	Section int
}

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption) http.Handler {
	r.Methods("GET").Path("/guide").Handler(
		kithttp.NewServer(
			func(ctx context.Context, request interface{}) (interface{}, error) {
				return request, nil
			},
			func(ctx context.Context, r *http.Request) (interface{}, error) {
				s := r.URL.Query().Get("s")
				section, _ := strconv.Atoi(s)
				// valid sections: 0 (tribes), 1 (buildings), 3 (FAQ)
				if s == "" {
					section = 0
				} else if section != 0 && section != 1 && section != 3 {
					section = 0
				}
				return data{Section: section}, nil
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
	return r
}
