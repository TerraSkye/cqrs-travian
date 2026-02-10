package create_world

import (
	"context"
	"encoding/json"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	mux "github.com/gorilla/mux"
	errors "github.com/pkg/errors"
	cqrs "github.com/terraskye/eventsourcing"
)

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, store cqrs.EventStore) http.Handler {
	handler := NewCommandHandler(store)
	r.Methods("POST").Path("/debug/travian/world").Handler(
		kithttp.NewServer(func(ctx context.Context, request any) (any, error) {

			result, err := handler(ctx, request.(Command))

			if err != nil {
				return nil, err
			}

			return result, nil
		},
			decodeCreateWorldRequest,
			EncodeCreateWorldRequest(),
			options...,
		))
	return r
}

func decodeCreateWorldRequest(ctx context.Context, r *http.Request) (interface{}, error) {

	var payload struct {
		Data struct {
			WorldID         string `json:"world_id"`
			Name            string `json:"name"`
			Seed            int64  `json:"seed"`
			TicksPerMinute  int    `json:"ticks_per_minute"`
			SpeedMultiplier int    `json:"speed_multiplier"`
			MapSize         int    `json:"map_size"`
		} `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		return nil, errors.WithStack(err)
	}

	var cmd = Command{
		WorldID:         uuid.MustParse(payload.Data.WorldID),
		Name:            payload.Data.Name,
		Seed:            payload.Data.Seed,
		TicksPerMinute:  payload.Data.TicksPerMinute,
		SpeedMultiplier: payload.Data.SpeedMultiplier,
		MapSize:         payload.Data.MapSize,
	}
	return cmd, nil
}

func EncodeCreateWorldRequest() kithttp.EncodeResponseFunc {
	return func(ctx context.Context, w http.ResponseWriter, body interface{}) error {
		w.WriteHeader(http.StatusOK)
		return json.NewEncoder(w).Encode(body)
	}
}
