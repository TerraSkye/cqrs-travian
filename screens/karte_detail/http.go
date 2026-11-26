package karte_detail

import (
	"bytes"
	"context"
	"embed"
	"html/template"
	"net/http"
	"strconv"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/terraskye/eventsourcing"
)

//go:embed template.html
var templateFS embed.FS

var tmpl = template.Must(template.New("template.html").ParseFS(templateFS, "template.html"))

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, bus *eventsourcing.QueryBus) http.Handler {

	// karte centered on tile Z
	r.Methods("GET").Path("/karte").Queries("d", "{\\d+}", "c", "{[a-z]\\d}").Handler(
		kithttp.NewServer(
			makeGerKarteDetailById(bus),
			decodeAjaXRequest,
			encodeLargeMapResponse,
			options...,
		),
	)

	return r
}

func decodeAjaXRequest(ctx context.Context, r *http.Request) (interface{}, error) {
	worldID, err := uuid.Parse(mux.Vars(r)["worldId"])
	if err != nil {
		return nil, err
	}

	tileId, _ := strconv.Atoi(r.URL.Query().Get("d"))

	return karteDetailRequest{
		worldID: worldID,
		tileID:  tileId,
	}, nil
}

func encodeLargeMapResponse(ctx context.Context, w http.ResponseWriter, response interface{}) error {
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return nil
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err := buf.WriteTo(w)
	return err

}
