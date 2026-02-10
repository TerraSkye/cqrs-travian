package verify_user_account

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
	r.Methods("POST").Path("/debug/travian/{id}/verify").Handler(
		kithttp.NewServer(func(ctx context.Context, request any) (any, error) {

			result, err := handler(ctx, request.(Command))

			if err != nil {
				return nil, err
			}

			return result, nil
		},
			decodeVerifyUserAccountRequest,
			EncodeVerifyUserAccountRequest(),
			options...,
		))
	return r
}

func decodeVerifyUserAccountRequest(ctx context.Context, r *http.Request) (interface{}, error) {

	var payload struct {
		Data struct {
			Username string `json:"username"`
			Token    string `json:"token"`
		} `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		return nil, errors.WithStack(err)
	}

	var cmd = Command{
		WorldID:  uuid.MustParse(mux.Vars(r)["id"]),
		Username: payload.Data.Username,
		Token:    payload.Data.Token,
	}
	return cmd, nil
}

func EncodeVerifyUserAccountRequest() kithttp.EncodeResponseFunc {
	return func(ctx context.Context, w http.ResponseWriter, body interface{}) error {
		w.WriteHeader(http.StatusOK)
		return json.NewEncoder(w).Encode(body)
	}
}
