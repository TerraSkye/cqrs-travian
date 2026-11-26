package tutorial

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
	Step int
}

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption) http.Handler {
	r.Methods("GET").Path("/tutorial").Handler(
		kithttp.NewServer(
			func(ctx context.Context, request interface{}) (interface{}, error) {
				return request, nil
			},
			func(ctx context.Context, r *http.Request) (interface{}, error) {
				step, _ := strconv.Atoi(r.URL.Query().Get("s"))
				if step < 1 || step > 5 {
					step = 1
				}
				return data{Step: step}, nil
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
