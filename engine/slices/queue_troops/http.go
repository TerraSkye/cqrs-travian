package queue_troops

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
	r.Methods("POST").Path("/debug/travian/{world_id}/villages/{village_id}/troops").Handler(
		kithttp.NewServer(func(ctx context.Context, request any) (any, error) {
			result, err := handler(ctx, request.(Command))
			if err != nil {
				return nil, err
			}
			return result, nil
		},
			decodeQueueTroopsRequest,
			encodeQueueTroopsResponse(),
			options...,
		))
	return r
}

func decodeQueueTroopsRequest(ctx context.Context, r *http.Request) (interface{}, error) {
	var payload struct {
		Data struct {
			PlayerID     string `json:"player_id"`
			TroopType    int    `json:"troop_type"`
			Amount       int    `json:"amount"`
			BuildingSlot int    `json:"building_slot"`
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
		TroopType:    support.TroopType(payload.Data.TroopType),
		Amount:       payload.Data.Amount,
		BuildingSlot: payload.Data.BuildingSlot,
	}
	return cmd, nil
}

func encodeQueueTroopsResponse() kithttp.EncodeResponseFunc {
	return func(ctx context.Context, w http.ResponseWriter, body interface{}) error {
		w.WriteHeader(http.StatusAccepted)
		return json.NewEncoder(w).Encode(body)
	}
}
