package queue_building

import (
	"context"
	"cqrs-travian/engine/support"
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
	r.Methods("POST").Path("/debug/travian/{world_id}/villages/{village_id}/buildings").Handler(
		kithttp.NewServer(func(ctx context.Context, request any) (any, error) {
			result, err := handler(ctx, request.(Command))
			if err != nil {
				return nil, err
			}
			return result, nil
		},
			decodeQueueBuildingRequest,
			encodeQueueBuildingResponse(),
			options...,
		))
	return r
}

func decodeQueueBuildingRequest(ctx context.Context, r *http.Request) (interface{}, error) {
	var payload struct {
		Data struct {
			PlayerID     string `json:"player_id"`
			Slot         int    `json:"slot"`
			BuildingType int    `json:"building_type"`
		} `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		return nil, errors.WithStack(err)
	}

	vars := mux.Vars(r)
	cmd := Command{
		WorldID:      uuid.MustParse(vars["world_id"]),
		VillageID:    uuid.MustParse(vars["village_id"]),
		PlayerID:     uuid.MustParse(payload.Data.PlayerID),
		QueueID:      uuid.New(),
		Slot:         payload.Data.Slot,
		BuildingType: support.BuildingType(payload.Data.BuildingType),
	}
	return cmd, nil
}

func encodeQueueBuildingResponse() kithttp.EncodeResponseFunc {
	return func(ctx context.Context, w http.ResponseWriter, body interface{}) error {
		w.WriteHeader(http.StatusAccepted)
		return json.NewEncoder(w).Encode(body)
	}
}
