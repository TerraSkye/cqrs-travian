package session

import (
	"context"
	"cqrs-travian/engine/events"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrUnknownPlayer   = errors.New("player not found in this world")
	ErrVillageNotOwned = errors.New("village does not belong to this player")
)

var _ cqrs.Command = (*SwitchActiveVillageCommand)(nil)

// SwitchActiveVillageCommand changes which village a session is currently
// acting from. WorldID, Username and SessionID must be resolved server-side
// from the caller's existing session (see query.go's GetSessionQuery) —
// never taken from client input — so a request can only ever switch its own
// session to one of its own villages.
type SwitchActiveVillageCommand struct {
	WorldID   uuid.UUID
	Username  string
	SessionID uuid.UUID
	VillageID uuid.UUID
}

func (c SwitchActiveVillageCommand) CommandType() string { return "session.SwitchActiveVillageCommand" }

func (c SwitchActiveVillageCommand) AggregateID() string {
	return c.WorldID.String()
}

// writeState is the event-sourced state used only to validate ownership
// before appending ActiveVillageSwitched. It intentionally duplicates some
// bookkeeping also kept by the live projection in projection.go — each
// keeps its own minimal view of the same events, consistent with how other
// slices in this project (e.g. queue_building/complete_building) each
// derive independent state from a shared event stream.
type writeState struct {
	playerIDByUsername map[string]uuid.UUID
	villageOwner       map[uuid.UUID]uuid.UUID // villageID -> playerID
}

func initialWriteState() writeState {
	return writeState{
		playerIDByUsername: make(map[string]uuid.UUID),
		villageOwner:       make(map[uuid.UUID]uuid.UUID),
	}
}

func evolveWrite(s writeState, envelope *cqrs.Envelope) writeState {
	switch event := envelope.Event.(type) {
	case *events.PlayerJoinedWorld:
		s.playerIDByUsername[event.Username] = event.PlayerID
		// The capital is created in its own stream; joining records its ID.
		s.villageOwner[event.VillageID] = event.PlayerID

	case *events.VillageFounded:
		s.villageOwner[event.VillageID] = event.PlayerID

	case *events.VillageConquered:
		// The village changes hands: the previous owner may no longer
		// switch to it, the new one may.
		s.villageOwner[event.VillageID] = event.NewOwnerID
	}
	return s
}

func decideSwitch(s writeState, cmd SwitchActiveVillageCommand) ([]cqrs.Event, error) {
	playerID, ok := s.playerIDByUsername[cmd.Username]
	if !ok {
		return nil, ErrUnknownPlayer
	}
	owner, ok := s.villageOwner[cmd.VillageID]
	if !ok || owner != playerID {
		return nil, ErrVillageNotOwned
	}

	return []cqrs.Event{
		&events.ActiveVillageSwitched{
			WorldID:   cmd.WorldID,
			Username:  cmd.Username,
			SessionID: cmd.SessionID,
			VillageID: cmd.VillageID,
		},
	}, nil
}

func NewSwitchActiveVillageCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd SwitchActiveVillageCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(
		eventStore,
		initialWriteState,
		evolveWrite,
		decideSwitch,
		cqrs.WithStreamState(cqrs.StreamExists{}))
}
