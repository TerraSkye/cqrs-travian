package cancel_building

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
	r.Methods("POST").Path("/debug/travian/{world_id}/villages/{village_id}/buildings/{queue_id}/cancel").Handler(
		kithttp.NewServer(func(ctx context.Context, request any) (any, error) {
			result, err := handler(ctx, request.(Command))
			if err != nil {
				return nil, err
			}
			return result, nil
		},
			decodeCancelBuildingRequest,
			encodeCancelBuildingResponse(),
			options...,
		))
	return r
}

func decodeCancelBuildingRequest(ctx context.Context, r *http.Request) (interface{}, error) {
	var payload struct {
		Data struct {
			PlayerID    string `json:"player_id"`
			CurrentTick int64  `json:"current_tick"`
		} `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		return nil, errors.WithStack(err)
	}

	vars := mux.Vars(r)
	cmd := Command{
		WorldID:     uuid.MustParse(vars["world_id"]),
		VillageID:   uuid.MustParse(vars["village_id"]),
		QueueID:     uuid.MustParse(vars["queue_id"]),
		PlayerID:    uuid.MustParse(payload.Data.PlayerID),
		CurrentTick: payload.Data.CurrentTick,
	}
	return cmd, nil
}

func encodeCancelBuildingResponse() kithttp.EncodeResponseFunc {
	return func(ctx context.Context, w http.ResponseWriter, body interface{}) error {
		w.WriteHeader(http.StatusAccepted)
		return json.NewEncoder(w).Encode(body)
	}
}
