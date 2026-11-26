package session

import (
	"context"
	"cqrs-travian/engine/slices/active_session"
	"encoding/json"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	mux "github.com/gorilla/mux"
	errors "github.com/pkg/errors"
	cqrs "github.com/terraskye/eventsourcing"
)

// MakeDebugHttpHandler exposes session inspection and village switching for
// local testing, since no logged-in game screen exists yet to host a real
// "switch village" link. WorldID/Username are always resolved server-side
// from the session via GetSessionQuery — the request only ever supplies
// SessionID and, for switching, the target VillageID.
func MakeDebugHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus, eventStore cqrs.EventStore) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	switchVillage := NewSwitchActiveVillageCommandHandler(eventStore)

	r.Methods("GET").Path("/debug/travian/session/{sessionId}").Handler(
		kithttp.NewServer(
			func(ctx context.Context, request any) (any, error) {
				sessionID := request.(uuid.UUID)
				return getSession(ctx, active_session.GetSessionQuery{SessionID: sessionID})
			},
			func(ctx context.Context, r *http.Request) (interface{}, error) {
				return uuid.Parse(mux.Vars(r)["sessionId"])
			},
			encodeJSONResponse(),
			options...,
		),
	)

	r.Methods("POST").Path("/debug/travian/session/switch-village").Handler(
		kithttp.NewServer(
			func(ctx context.Context, request any) (any, error) {
				req := request.(switchVillageRequest)

				current, err := getSession(ctx, active_session.GetSessionQuery{SessionID: req.SessionID})
				if err != nil {
					return nil, err
				}
				if !current.Found {
					return nil, errors.New("session not found")
				}

				return switchVillage(ctx, SwitchActiveVillageCommand{
					WorldID:   current.WorldID,
					Username:  current.Username,
					SessionID: req.SessionID,
					VillageID: req.VillageID,
				})
			},
			decodeSwitchVillageRequest,
			encodeJSONResponse(),
			options...,
		),
	)

	return r
}

type switchVillageRequest struct {
	SessionID uuid.UUID `json:"session_id"`
	VillageID uuid.UUID `json:"village_id"`
}

func decodeSwitchVillageRequest(ctx context.Context, r *http.Request) (interface{}, error) {
	var payload struct {
		Data switchVillageRequest `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		return nil, errors.WithStack(err)
	}
	return payload.Data, nil
}

func encodeJSONResponse() kithttp.EncodeResponseFunc {
	return func(ctx context.Context, w http.ResponseWriter, body interface{}) error {
		w.Header().Set("Content-Type", "application/json")
		return json.NewEncoder(w).Encode(body)
	}
}
