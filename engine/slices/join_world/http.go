package join_world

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
	r.Methods("POST").Path("/debug/travian/{id}/join").Handler(
		kithttp.NewServer(func(ctx context.Context, request any) (any, error) {

			result, err := handler(ctx, request.(Command))

			if err != nil {
				return nil, err
			}

			return result, nil
		},
			decodeJoinWorldRequest,
			EncodeJoinWorldRequest(),
			options...,
		))
	return r
}

func decodeJoinWorldRequest(ctx context.Context, r *http.Request) (interface{}, error) {

	var payload struct {
		Data struct {
			PlayerID string `json:"player_id"`
			Username string `json:"username"`
		} `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		return nil, errors.WithStack(err)
	}

	var cmd = Command{
		WorldID:   uuid.MustParse(mux.Vars(r)["id"]),
		PlayerID:  uuid.MustParse(payload.Data.PlayerID),
		VillageID: uuid.New(),
		Username:  payload.Data.Username,
	}
	return cmd, nil
}

func EncodeJoinWorldRequest() kithttp.EncodeResponseFunc {
	return func(ctx context.Context, w http.ResponseWriter, body interface{}) error {
		w.WriteHeader(http.StatusOK)
		return json.NewEncoder(w).Encode(body)
	}
}
