package advance_tick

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
	r.Methods("POST").Path("/debug/travian/adcance").Handler(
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
			WorldID   string `json:"world_id"`
			TickCount int64  `json:"tick_count"`
		} `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		return nil, errors.WithStack(err)
	}

	var cmd = Command{
		WorldID:   uuid.MustParse(payload.Data.WorldID),
		TickCount: payload.Data.TickCount,
	}
	return cmd, nil
}

func EncodeCreateWorldRequest() kithttp.EncodeResponseFunc {
	return func(ctx context.Context, w http.ResponseWriter, body interface{}) error {
		w.WriteHeader(http.StatusOK)
		return json.NewEncoder(w).Encode(body)
	}
}
