package demolish_building

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	mux "github.com/gorilla/mux"
	errors "github.com/pkg/errors"
	cqrs "github.com/terraskye/eventsourcing"
)

func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, store cqrs.EventStore) http.Handler {
	handler := NewDemolishCommandHandler(store)
	r.Methods("POST").Path("/debug/travian/{world_id}/villages/{village_id}/buildings/{slot}/demolish").Handler(
		kithttp.NewServer(func(ctx context.Context, request any) (any, error) {
			result, err := handler(ctx, request.(DemolishBuildingCommand))
			if err != nil {
				return nil, err
			}
			return result, nil
		},
			decodeDemolishBuildingRequest,
			encodeDemolishBuildingResponse(),
			options...,
		))
	return r
}

func decodeDemolishBuildingRequest(ctx context.Context, r *http.Request) (interface{}, error) {
	var payload struct {
		Data struct {
			PlayerID string `json:"player_id"`
		} `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		return nil, errors.WithStack(err)
	}

	vars := mux.Vars(r)
	slot, err := strconv.Atoi(vars["slot"])
	if err != nil {
		return nil, errors.WithStack(err)
	}

	cmd := DemolishBuildingCommand{
		WorldID:   uuid.MustParse(vars["world_id"]),
		VillageID: uuid.MustParse(vars["village_id"]),
		PlayerID:  uuid.MustParse(payload.Data.PlayerID),
		Slot:      slot,
	}
	return cmd, nil
}

func encodeDemolishBuildingResponse() kithttp.EncodeResponseFunc {
	return func(ctx context.Context, w http.ResponseWriter, body interface{}) error {
		w.WriteHeader(http.StatusAccepted)
		return json.NewEncoder(w).Encode(body)
	}
}
