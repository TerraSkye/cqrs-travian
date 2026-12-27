package bots

import (
	"encoding/binary"
	"hash/fnv"

	"cqrs-travian/engine/support"

	"github.com/google/uuid"
)

// A bot looks at a village again between MinReaction and MaxReaction
// game seconds after something happened there (it joined, its build
// finished or was cancelled), as a player checking in would: divided by
// the world's speed, so a 100x world's bots keep up with its builds.
const (
	MinReaction = 60
	MaxReaction = 300
)

// ReactionTicks is how many ticks after tick the bot of village looks at
// it again. The jitter comes from the village and the tick, not from a
// random source, so replaying the events puts every bot on the same
// pace.
func ReactionTicks(village uuid.UUID, tick int64, speed int) int64 {
	h := fnv.New64a()
	h.Write(village[:])
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(tick))
	h.Write(b[:])
	seconds := MinReaction + int64(h.Sum64()%uint64(MaxReaction-MinReaction+1))
	ticks := seconds / int64(max(speed, 1)) / support.SecondsPerTick
	return max(ticks, 1)
}
