/*
Package spawnable_tiles_collection provides a read projection that tracks which
map tiles are currently available as player spawn locations.

This is a query-side projection (no commands, no events emitted). It listens to the
world event stream and maintains an in-memory set of valid, unoccupied tiles that the
join_world command handler can request at the moment a player registers.

# User Story

As the game engine,
I want to know which tiles are valid and free at any given moment,
So that join_world can assign a spawn location without scanning the full map.

# What Makes a Tile Spawnable

Every 4-4-4-6 (layout 3) village tile on the map is marked spawnable in one pass
when WorldCreated arrives. A tile stays in the spawnable set until it is claimed:

 1. It is a village tile (TileType == Village, not an oasis)
 2. It has resource layout 3 ("4-4-4-6") — the balanced layout required for starting villages
 3. It has not been claimed by a PlayerJoinedWorld, VillageCreated, or VillageFounded event
 4. Its distance from the map centre falls within the current spawn ring (see below)

# Spawn Ring — Occupancy-Driven, Not Purely Time-Based (verified T3.6)

Real T3.6 grows the settled area's edge as spawn tiles FILL UP — driven by
occupancy (how many players have registered), not a wall-clock/tick timer directly.
Early registrants land near the centre; later registrants land further out, on the
edge of the already-settled area. This keeps small, newly-registered players away
from established players near the centre so they aren't instantly farmed.

	occupancyRadius = sqrt(occupiedCount / (π × spawnTileDensity)) × HeadroomFactor
	timeRadius      = (secondsElapsed / SecondsPerExpansion) × WorldSpeed   (a tick is support.SecondsPerTick seconds)
	effectiveRadius = max(timeRadius, occupancyRadius, MinSpawnRadius)

	radiusMin = 2 × effectiveRadius
	radiusMax = 4 × effectiveRadius

timeRadius is kept only as a FLOOR: a brand-new, empty server still gets a sensible
starting ring instead of every early player stacking on the handful of innermost
tiles at tick 0. occupancyRadius is what actually drives expansion during normal
play — it grows faster than the clock during a registration rush, and stays tight
during slow registration, matching the real "edge of settled area" behaviour.

spawnTileDensity (fraction of all tiles that are layout-3) is computed once from
the generated map on WorldCreated. occupiedCount is incremented every time a tile
is successfully claimed. Both radiusMinSq/radiusMaxSq are recomputed on every Tick
AND on every claim, since occupancy can change the ring between ticks.

All distances are compared as squared values to avoid floating-point square roots.
Both radii are clamped to the world boundary (halfSize²).

Constants:
  - SecondsPerExpansion = 5 × 3600 (game seconds the time-floor radius takes to grow by one step)
  - WorldSpeed        = 1.0 (time-floor growth rate multiplier, scales with game speed)
  - MinSpawnRadius    = 1   (minimum ring size at game start)
  - HeadroomFactor    = 1.3 (empty edge beyond current occupancy, so new players
    don't land immediately adjacent to the last-placed player)

Known simplification: distance is computed as raw Euclidean (x²+y²), not the
toroidal wraparound distance. Negligible near the centre (where early spawns land);
should be aligned to a toroidal delta() if far-out/late-game spawn precision ever
matters (see spawn_algo.go, which has the same simplification).

# Quadrant Partitioning

The map is divided into four quadrants around (0, 0):
  - NW: x ≤ 0, y ≥ 0
  - NE: x ≥ 0, y ≥ 0
  - SW: x ≤ 0, y ≤ 0
  - SE: x ≥ 0, y ≤ 0

Tiles on axes belong to two quadrants simultaneously. The projection tracks
availability per quadrant so that join_world can prefer a player's chosen sector
without re-scanning the full map.

# Fallback Order When Preferred Quadrant Is Full

 1. Try preferred quadrant within spawn ring
 2. Try each other quadrant (shuffled randomly) within spawn ring
 3. Try the entire map (any quadrant, full radius) as last resort

# Events Consumed

  - WorldCreated: builds the world from seed/size, marks every 4-4-4-6 village
    tile spawnable, and computes spawnTileDensity
  - Tick: advances the current tick counter and recomputes the spawn ring
  - PlayerJoinedWorld: claims the tile as soon as join_world reserves it; the
    VillageCreated that village_creation records later claims it again, which
    is idempotent
  - VillageCreated: claims the tile, increments occupiedCount, recomputes the ring
  - VillageFounded: claims the tile, increments occupiedCount, recomputes the ring

Note: VillageDestroyed does not currently restore a tile to the available set
because the destroyed-village event does not carry a coordinate.

# Query

HandleQuery(Query{Quadrant}) returns every currently-spawnable tile within the
current spawn ring, restricted to the given quadrant (or all four quadrants for
support.QuadrantRandom / an unrecognised value). It returns candidates only —
callers (e.g. join_world) pick a tile from the result themselves.
*/
package spawnable_tiles_collection
