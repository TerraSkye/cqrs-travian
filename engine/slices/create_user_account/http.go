package create_user_account

import (
	"context"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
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
	r.Methods("POST").Path("/debug/travian/{id}/register").Handler(
		kithttp.NewServer(func(ctx context.Context, request any) (any, error) {

			result, err := handler(ctx, request.(Command))

			if err != nil {
				return nil, err
			}

			return result, nil
		},
			decodeCreateUserAccountRequest,
			EncodeCreateUserAccountRequest(),
			options...,
		))
	return r
}

func decodeCreateUserAccountRequest(ctx context.Context, r *http.Request) (interface{}, error) {

	var payload struct {
		Data struct {
			Username string `json:"username"`
			Email    string `json:"email"`
			Password string `json:"password"`
			Tribe    string `json:"tribe"`
			Quadrant string `json:"quadrant"`
		} `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		return nil, errors.WithStack(err)
	}

	var cmd = Command{
		WorldID:  uuid.MustParse(mux.Vars(r)["id"]),
		Username: payload.Data.Username,
		Email:    payload.Data.Email,
		Password: payload.Data.Password,
		Tribe:    support.Tribe(payload.Data.Tribe),
		Quadrant: world.Quadrant(payload.Data.Quadrant),
	}
	return cmd, nil
}

func EncodeCreateUserAccountRequest() kithttp.EncodeResponseFunc {
	return func(ctx context.Context, w http.ResponseWriter, body interface{}) error {
		w.WriteHeader(http.StatusOK)
		return json.NewEncoder(w).Encode(body)
	}
}
