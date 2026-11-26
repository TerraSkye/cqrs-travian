/*
Package session tracks each logged-in session's server-side context: which
account it belongs to, and which single village it is currently "acting
from".

A session is always scoped to exactly one village at a time. That village
id is deliberately never carried in the URL or request — it lives here,
server-side, keyed by the opaque SessionID issued at login (see
events.PlayerLoggedIn.SessionID) and stored in the player's session cookie.

# Why not per-account?

If a player has two tabs open (two SessionIDs), switching village in one
does not affect the other — each session/tab has its own "acting from"
village. This matches "which village this browser tab is looking at", not a
persistent account-wide setting.

# Default Village

The moment a session is created (PlayerLoggedIn), ActiveVillageID defaults
to the account's capital village — the village created with IsCapital=true
during join_world, the only village every account is guaranteed to have.

# Write Side (SwitchActiveVillageCommand)

Kept event-sourced like every other mutation in this project, rather than
writing directly into the projection, so the one architectural rule (all
writes go through commands → events → projections) stays uniform even for
what is otherwise pure navigation state.

WorldID, Username, and SessionID must always be resolved server-side from
the caller's own session (via GetSessionQuery) before dispatching this
command — never taken from client-supplied form/query values — so a
request can only ever switch its own session, to one of its own villages.

# Read Side (GetSessionQuery)

A live, event-driven projection (same style as world_listing/
spawnable_tiles_collection) mapping SessionID -> {WorldID, Username,
ActiveVillageID}. Intentionally duplicates minimal ownership bookkeeping
also kept by the write side's own event-sourced state — consistent with how
other slices in this project (e.g. queue_building/complete_building) each
derive independent state from a shared event stream rather than sharing it.

# Events Consumed

- PlayerJoinedWorld: resolves PlayerID -> Username (VillageCreated only carries PlayerID)
- VillageCreated: records the account's capital village (IsCapital == true)
- PlayerLoggedIn: creates the session, defaulting ActiveVillageID to the capital village
- ActiveVillageSwitched: updates ActiveVillageID for the switching session
- VillageFounded (write side only): records ownership of additional, non-capital villages

# Errors

- ErrUnknownPlayer: Username has no known PlayerID in this world (never joined)
- ErrVillageNotOwned: VillageID does not belong to this player
*/
package session
