package homepage

import (
	"context"
	"cqrs-travian/engine/slices/world_listing"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/terraskye/eventsourcing"
)

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, bus *eventsourcing.QueryBus) http.Handler {

	availableWorlds := eventsourcing.NewQueryGateway[world_listing.Query, *world_listing.ReadModel](bus)

	r.Methods("GET").Path("/").Handler(
		kithttp.NewServer(
			func(ctx context.Context, request interface{}) (response interface{}, err error) {

				worlds, err := availableWorlds(ctx, world_listing.Query{})

				// return my view
				return worlds.Data, nil
			},
			kithttp.NopRequestDecoder,
			func(ctx context.Context, writer http.ResponseWriter, i interface{}) error {

				writer.Header().Set("Content-Type", "text/html; charset=utf-8")
				worlds, _ := i.([]world_listing.World)
				if err := page(worlds).Render(ctx, writer); err != nil {
					http.Error(writer, err.Error(), http.StatusInternalServerError)
				}
				return nil
			},
			options...,
		),
	)
	return r
}
