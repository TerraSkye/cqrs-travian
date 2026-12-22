// Package activity records when each player last requested a page, as the
// legacy users.timestamp did (updated on every request), for the alliance
// member list's online column. It is kept in memory only, outside the event
// log: a page request is not a domain fact, and recording every one as an
// event would flood the store. After a restart everyone is unseen until
// their next request.
package activity

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type key struct {
	world    uuid.UUID
	username string
}

var (
	mu   sync.RWMutex
	seen = map[key]time.Time{}
)

// Touch records that the player requested a page at t.
func Touch(world uuid.UUID, username string, t time.Time) {
	mu.Lock()
	defer mu.Unlock()
	seen[key{world, username}] = t
}

// LastSeen is when the player last requested a page, if since the start.
func LastSeen(world uuid.UUID, username string) (time.Time, bool) {
	mu.RLock()
	defer mu.RUnlock()
	t, ok := seen[key{world, username}]
	return t, ok
}

// Status is the legacy overview.tpl online column for a player last seen
// at last, as of now: 1 now online (the last 10 minutes), 2 offline (the
// last day), 3 the last 3 days, 4 the last 7 days, 5 inactive (longer, or
// never seen).
func Status(last time.Time, ok bool, now time.Time) int {
	if !ok {
		return 5
	}
	switch ago := now.Sub(last); {
	case ago < 10*time.Minute:
		return 1
	case ago < 24*time.Hour:
		return 2
	case ago < 3*24*time.Hour:
		return 3
	case ago < 7*24*time.Hour:
		return 4
	}
	return 5
}
