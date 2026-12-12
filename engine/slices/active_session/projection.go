package active_session

import (
	"context"
	"cqrs-travian/engine/events"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

// ProjectionName names the projection that keeps this read model up to date.
const ProjectionName = "session"

type sessionInfo struct {
	WorldID         uuid.UUID
	Username        string
	ActiveVillageID uuid.UUID
}

var (
	mu       sync.Mutex
	sessions = make(map[uuid.UUID]sessionInfo) // sessionID -> info
	// capitalVillage is the default ActiveVillageID a session gets the
	// moment it logs in, keyed by "worldID:username".
	capitalVillage = make(map[string]uuid.UUID)

	// playerUsername resolves VillageCreated's PlayerID back to a username,
	// fed by PlayerJoinedWorld (which always comes before VillageCreated
	// for the same player: village_creation creates the village after
	// join_world records the join).
	playerUsername = make(map[uuid.UUID]string)
)

type Projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &Projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onPlayerJoinedWorld),
		cqrs.OnEvent(p.onVillageCreated),
		cqrs.OnEvent(p.onPlayerLoggedIn),
		cqrs.OnEvent(p.onActiveVillageSwitched),
		cqrs.OnEvent(p.onVillageConquered),
	)
}

// onVillageConquered moves the previous owner's sessions off the taken
// village, back to their capital (a capital cannot be conquered).
func (p *Projector) onVillageConquered(ctx context.Context, event *events.VillageConquered) error {
	mu.Lock()
	defer mu.Unlock()
	username, ok := playerUsername[event.PreviousOwnerID]
	if !ok {
		return nil
	}
	for sessionID, info := range sessions {
		if info.WorldID == event.WorldID && info.Username == username && info.ActiveVillageID == event.VillageID {
			info.ActiveVillageID = capitalVillage[capitalKey(event.WorldID, username)]
			sessions[sessionID] = info
		}
	}
	return nil
}

func capitalKey(worldID uuid.UUID, username string) string {
	return worldID.String() + ":" + username
}

func (p *Projector) onPlayerJoinedWorld(ctx context.Context, event *events.PlayerJoinedWorld) error {
	mu.Lock()
	defer mu.Unlock()
	playerUsername[event.PlayerID] = event.Username
	return nil
}

func (p *Projector) onVillageCreated(ctx context.Context, event *events.VillageCreated) error {
	mu.Lock()
	defer mu.Unlock()
	if !event.IsCapital {
		return nil
	}
	username, ok := playerUsername[event.PlayerID]
	if !ok {
		return nil
	}
	capitalVillage[capitalKey(event.WorldID, username)] = event.VillageID

	// Backfill any session(s) already created for this account before its
	// capital village existed. PlayerLoggedIn and VillageCreated come from
	// independent event-bus subscribers (login dispatches immediately;
	// join_world only runs once join_verified_users reacts to
	// UserAccountVerified), so PlayerLoggedIn can arrive first — this
	// projection has to tolerate either order.
	for sessionID, info := range sessions {
		if info.WorldID == event.WorldID && info.Username == username && info.ActiveVillageID == uuid.Nil {
			info.ActiveVillageID = event.VillageID
			sessions[sessionID] = info
		}
	}
	return nil
}

// onPlayerLoggedIn creates the session entry, defaulting ActiveVillageID to
// the account's capital village.
func (p *Projector) onPlayerLoggedIn(ctx context.Context, event *events.PlayerLoggedIn) error {
	mu.Lock()
	defer mu.Unlock()
	sessions[event.SessionID] = sessionInfo{
		WorldID:         event.WorldID,
		Username:        event.Username,
		ActiveVillageID: capitalVillage[capitalKey(event.WorldID, event.Username)],
	}
	return nil
}

func (p *Projector) onActiveVillageSwitched(ctx context.Context, event *events.ActiveVillageSwitched) error {
	mu.Lock()
	defer mu.Unlock()
	info, ok := sessions[event.SessionID]
	if !ok {
		return nil
	}
	info.ActiveVillageID = event.VillageID
	sessions[event.SessionID] = info
	return nil
}

// Reset empties the read model so the projection can be rebuilt from the log.
func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	sessions = make(map[uuid.UUID]sessionInfo)
	capitalVillage = make(map[string]uuid.UUID)
	playerUsername = make(map[uuid.UUID]string)
	return nil
}
