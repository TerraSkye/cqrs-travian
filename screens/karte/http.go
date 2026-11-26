package karte

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/terraskye/eventsourcing"
)

//go:embed small.html
var smallTemplateFS embed.FS

//go:embed large.html
var largeTemplateFS embed.FS

// templateFuncs are shared by small.html and large.html so both can emit a
// tile cluster as an actual JS array literal for unx.js's m_c.ad, rather
// than html/template's default Go-value formatting.
var templateFuncs = template.FuncMap{
	"json": func(v interface{}) (template.JS, error) {
		b, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		return template.JS(b), nil
	},
}

var small = template.Must(template.New("small.html").Funcs(templateFuncs).ParseFS(smallTemplateFS, "small.html"))
var large = template.Must(template.New("large.html").Funcs(templateFuncs).ParseFS(largeTemplateFS, "large.html"))

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, bus *eventsourcing.QueryBus) http.Handler {

	// follow up request based on navigation
	r.Methods("GET").Path("/karte").Queries("f", "k{\\d+}").Handler(
		kithttp.NewServer(
			makeGetKaretByCoordinate(bus),
			decodeAjaXRequest,
			encodeJsonMap(),
			options...,
		),
	)

	// karte centered on tile Z
	r.Methods("GET").Path("/karte").Queries("z", "{\\d+}", "c", "{[a-z]\\d}").Handler(
		kithttp.NewServer(
			makeGerKarteByTileId(bus),
			decoder(7),
			encodeSmallMapResponse,
			options...,
		),
	)

	// large karte centered on tile Z
	r.Methods("GET").Path("/karte2").Queries("z", "{\\d+}").Handler(
		kithttp.NewServer(
			makeGerKarteByTileId(bus),
			decoder(13),
			encodeLargeMapResponse,
			options...,
		),
	)

	// load karte centered around the current active village
	r.Methods("GET").Path("/karte").Handler(
		kithttp.NewServer(
			makeGetKarteByActiveVillageID(bus),
			decoderDefault(7),
			encodeSmallMapResponse,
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
	v := r.URL.Query()
	x, err := strconv.Atoi(v.Get("x"))
	if err != nil {
		return nil, err
	}
	xx, err := strconv.Atoi(v.Get("xx"))
	if err != nil {
		return nil, err
	}
	y, err := strconv.Atoi(v.Get("y"))
	if err != nil {
		return nil, err
	}
	yy, err := strconv.Atoi(v.Get("yy"))
	if err != nil {
		return nil, err
	}
	return karteDataByCoordinateRequest{
		worldID: worldID,
		x:       x,
		xx:      xx,
		y:       y,
		yy:      yy,
	}, nil
}

func decoder(zoomLevel int) kithttp.DecodeRequestFunc {
	return func(_ context.Context, r *http.Request) (interface{}, error) {
		worldID, err := uuid.Parse(mux.Vars(r)["worldId"])
		if err != nil {
			return nil, err
		}

		tileID, err := strconv.Atoi(r.FormValue("z"))

		if err != nil {
			return nil, err
		}

		return karteDataRequest{
			worldID: worldID,
			tileID:  tileID,
			zoom:    zoomLevel,
		}, nil
	}
}

func decoderDefault(zoomLevel int) kithttp.DecodeRequestFunc {
	return func(_ context.Context, r *http.Request) (interface{}, error) {
		worldID, err := uuid.Parse(mux.Vars(r)["worldId"])
		if err != nil {
			return nil, err
		}

		return karteDefaultRequest{
			worldID: worldID,
			zoom:    zoomLevel,
		}, nil
	}
}

func encodeLargeMapResponse(ctx context.Context, w http.ResponseWriter, response interface{}) error {
	var buf bytes.Buffer
	if err := large.Execute(&buf, response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return nil
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err := buf.WriteTo(w)
	return err

}

func encodeSmallMapResponse(ctx context.Context, w http.ResponseWriter, response interface{}) error {

	var buf bytes.Buffer
	if err := small.Execute(&buf, response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return nil
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err := buf.WriteTo(w)
	return err

}

// encodeJsonMap serves the ajax.php?f=k7 map-scroll response as the same
// row-major grid of positional tuples as m_c.ad (via Tile.MarshalJSON), so
// unx.js's xg()/we() can splice the refreshed tiles back into m_c.ad after
// a scroll exactly as it does on initial page load.
func encodeJsonMap() kithttp.EncodeResponseFunc {

	return func(ctx context.Context, writer http.ResponseWriter, i interface{}) error {

		resp := i.(karteResponse)

		writer.Header().Set("Content-Type", "application/json;")
		return json.NewEncoder(writer).Encode(resp.Tiles)
	}
}
